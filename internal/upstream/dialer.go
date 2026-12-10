// Package upstream dials upstream proxies of any supported protocol.
//
// An upstream may be an HTTP proxy, an HTTPS proxy (TLS to the proxy itself),
// or a SOCKS5 proxy. The same dialer serves the forwarder, the health checker
// and the exit-IP prober.
package upstream

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Dialer opens connections through an upstream proxy.
type Dialer struct {
	Type     string
	Server   string
	Port     int
	Username string
	Password string
	Timeout  time.Duration

	// detected remembers the protocol that answered, when the type was
	// "auto" and the protocol had to be found out.
	detected string
}

// New builds a dialer from the stored proxy fields.
func New(kind, server string, port int, username, password string, timeout time.Duration) *Dialer {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Dialer{Type: strings.ToLower(kind), Server: server, Port: port,
		Username: username, Password: password, Timeout: timeout}
}

// ErrAuth is returned when the upstream rejects the supplied credentials.
var ErrAuth = errors.New("上游代理认证失败")

// Dial opens a tunnel to target through the upstream proxy.
func (d *Dialer) Dial(ctx context.Context, network, target string) (net.Conn, error) {
	switch d.Type {
	case "socks5", "socks5h":
		return d.dialSOCKS5(ctx, network, target)
	case "https":
		return d.dialHTTPS(ctx, network, target)
	case "auto":
		return d.dialAuto(ctx, network, target)
	default:
		return d.dialHTTP(ctx, network, target)
	}
}

// dialAuto finds out which protocol the upstream speaks.
//
// The workspace offers an "auto" mode for proxies that were pasted without
// their protocol. The protocols are tried in turn: the one that answers
// wins, and the result is remembered for the next connection.
func (d *Dialer) dialAuto(ctx context.Context, network, target string) (net.Conn, error) {
	if d.detected != "" {
		return d.dialDetected(ctx, network, target, d.detected)
	}
	var lastErr error
	for _, kind := range []string{"http", "socks5"} {
		conn, err := d.dialDetected(ctx, network, target, kind)
		if err == nil {
			d.detected = kind
			return conn, nil
		}
		lastErr = err
	}
	// The TLS variant is tried last, because it is the slowest.
	conn, err := d.dialDetected(ctx, network, target, "https")
	if err == nil {
		d.detected = "https"
		return conn, nil
	}
	lastErr = err
	return nil, fmt.Errorf("无法识别上游代理协议: %w", lastErr)
}

// dialDetected opens a tunnel with a known protocol.
func (d *Dialer) dialDetected(ctx context.Context, network, target, kind string) (net.Conn, error) {
	switch kind {
	case "socks5", "socks5h":
		return d.dialSOCKS5(ctx, network, target)
	case "https":
		return d.dialHTTPS(ctx, network, target)
	default:
		return d.dialHTTP(ctx, network, target)
	}
}

// DetectedType reports the protocol that answered, when the dialer was built
// with the type "auto" and had to find the protocol out.
func (d *Dialer) DetectedType() string {
	if d.detected == "" {
		return ""
	}
	return d.detected
}

// DialOver performs the proxy handshake on a connection that is already open.
//
// It is how a chain is built: the connection reaches the upstream proxy
// through a relay node, and the handshake with the upstream proxy itself
// then runs over that connection.
func (d *Dialer) DialOver(ctx context.Context, conn net.Conn, target string) (net.Conn, error) {
	switch d.Type {
	case "socks5", "socks5h":
		reader, err := d.handshakeSOCKS5(ctx, conn, target)
		if err != nil {
			return nil, err
		}
		return &Conn{Conn: conn, reader: reader}, nil
	default:
		reader, err := d.handshakeHTTP(ctx, conn, target)
		if err != nil {
			return nil, err
		}
		return &Conn{Conn: conn, reader: reader}, nil
	}
}

// DialTarget dials the host of the upstream proxy itself, without any
// handshake. The result is the first hop of a chain.
func (d *Dialer) DialTarget(ctx context.Context, network string) (net.Conn, error) {
	return d.connect(ctx, network)
}

// DialDirect connects to the upstream proxy without any handshake. It serves
// plain HTTP proxying, where the absolute-form request is forwarded as is.
func (d *Dialer) DialDirect(ctx context.Context, network string) (net.Conn, error) {
	conn, err := d.connect(ctx, network)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(d.Timeout))
	return conn, nil
}

// dialHTTP opens a plain HTTP CONNECT tunnel to the upstream.
func (d *Dialer) dialHTTP(ctx context.Context, network, target string) (net.Conn, error) {
	conn, err := d.connect(ctx, network)
	if err != nil {
		return nil, err
	}
	reader, err := d.handshakeHTTP(ctx, conn, target)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Conn{Conn: conn, reader: reader}, nil
}

// dialHTTPS opens a TLS session to the upstream proxy, then issues CONNECT.
func (d *Dialer) dialHTTPS(ctx context.Context, network, target string) (net.Conn, error) {
	conn, err := d.connect(ctx, network)
	if err != nil {
		return nil, err
	}
	tlsConn := tls.Client(conn, &tls.Config{ServerName: d.Server})
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("TLS 握手失败: %w", err)
	}
	reader, err := d.handshakeHTTP(ctx, tlsConn, target)
	if err != nil {
		tlsConn.Close()
		return nil, err
	}
	return &Conn{Conn: tlsConn, reader: reader}, nil
}

// Conn is a proxied connection that keeps any bytes the upstream sent right
// after its handshake, so that the tunnel starts at the correct offset.
type Conn struct {
	net.Conn
	reader *bufio.Reader
}

// Read pulls data from the buffered reader that wraps the connection.
func (c *Conn) Read(p []byte) (int, error) { return c.reader.Read(p) }

// CloseWrite half-closes the write side so the peer observes an EOF.
func (c *Conn) CloseWrite() error {
	type closeWriter interface{ CloseWrite() error }
	if cw, ok := c.Conn.(closeWriter); ok {
		return cw.CloseWrite()
	}
	return nil
}

// handshakeDeadline returns the point in time at which the handshake with the
// upstream proxy has to be finished.
//
// The connection phase and the handshake phase share one budget. Giving the
// handshake a fresh full timeout would let the two phases add up, and a probe
// that was asked for six seconds could then take twice as long — long enough
// for the gateway in front of the workspace to drop the request before the
// answer arrives.
func (d *Dialer) handshakeDeadline(ctx context.Context) time.Time {
	budget := d.Timeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < budget {
			budget = remaining
		}
	}
	if budget <= 0 {
		budget = time.Millisecond
	}
	return time.Now().Add(budget)
}

// handshakeHTTP performs the CONNECT request against an HTTP proxy.
func (d *Dialer) handshakeHTTP(ctx context.Context, conn net.Conn, target string) (*bufio.Reader, error) {
	var req strings.Builder
	req.WriteString("CONNECT " + target + " HTTP/1.1\r\n")
	req.WriteString("Host: " + target + "\r\n")
	if d.Username != "" {
		credential := base64.StdEncoding.EncodeToString([]byte(d.Username + ":" + d.Password))
		req.WriteString("Proxy-Authorization: Basic " + credential + "\r\n")
	}
	req.WriteString("Proxy-Connection: keep-alive\r\n\r\n")

	_ = conn.SetDeadline(d.handshakeDeadline(ctx))
	if _, err := io.WriteString(conn, req.String()); err != nil {
		return nil, fmt.Errorf("写入 CONNECT 失败: %w", err)
	}
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		return nil, fmt.Errorf("读取 CONNECT 响应失败: %w", err)
	}
	if status == http.StatusProxyAuthRequired {
		return nil, ErrAuth
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("上游拒绝 CONNECT: %d", status)
	}
	// Clear the deadline so the tunnel can carry live traffic.
	_ = conn.SetDeadline(time.Time{})
	return reader, nil
}

// readStatusLine parses the status line and headers of a proxy response. The
// standard library cannot be used here because it would treat the tunnel as a
// response body and consume the payload.
func readStatusLine(reader *bufio.Reader) (int, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 {
		return 0, fmt.Errorf("响应格式无效")
	}
	status, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, fmt.Errorf("状态码无效: %w", err)
	}
	// Consume the headers.
	for {
		header, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		if strings.TrimSpace(header) == "" {
			break
		}
	}
	return status, nil
}

// dialSOCKS5 performs the SOCKS5 greeting and CONNECT handshake.
func (d *Dialer) dialSOCKS5(ctx context.Context, network, target string) (net.Conn, error) {
	conn, err := d.connect(ctx, network)
	if err != nil {
		return nil, err
	}
	reader, err := d.handshakeSOCKS5(ctx, conn, target)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Conn{Conn: conn, reader: reader}, nil
}

// handshakeSOCKS5 negotiates username/password authentication with the upstream.
func (d *Dialer) handshakeSOCKS5(ctx context.Context, conn net.Conn, target string) (*bufio.Reader, error) {
	host, portText, err := net.SplitHostPort(target)
	if err != nil {
		return nil, fmt.Errorf("目标地址无效: %w", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return nil, fmt.Errorf("目标端口无效: %w", err)
	}

	_ = conn.SetDeadline(d.handshakeDeadline(ctx))
	defer conn.SetDeadline(time.Time{})

	reader := bufio.NewReader(conn)

	// Greeting: offer username/password only.
	greeting := []byte{0x05, 0x01, 0x02}
	if _, err := conn.Write(greeting); err != nil {
		return nil, fmt.Errorf("SOCKS5 问候失败: %w", err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(reader, reply); err != nil {
		return nil, fmt.Errorf("读取 SOCKS5 问候响应失败: %w", err)
	}
	if reply[0] != 0x05 {
		return nil, errors.New("上游不是 SOCKS5 代理")
	}
	switch reply[1] {
	case 0x00:
		// No authentication required.
	case 0x02:
		if d.Username == "" {
			return nil, ErrAuth
		}
		if err := socks5Auth(conn, reader, d.Username, d.Password); err != nil {
			return nil, err
		}
	case 0xff:
		return nil, errors.New("上游拒绝所有认证方式")
	default:
		return nil, fmt.Errorf("未知的 SOCKS5 认证方式: %d", reply[1])
	}

	// CONNECT request.
	request := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			request = append(request, 0x01)
			request = append(request, v4...)
		} else {
			request = append(request, 0x04)
			request = append(request, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			return nil, errors.New("域名过长")
		}
		request = append(request, 0x03, byte(len(host)))
		request = append(request, host...)
	}
	var portBytes [2]byte
	binary.BigEndian.PutUint16(portBytes[:], uint16(port))
	request = append(request, portBytes[:]...)

	if _, err := conn.Write(request); err != nil {
		return nil, fmt.Errorf("SOCKS5 请求失败: %w", err)
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(reader, head); err != nil {
		return nil, fmt.Errorf("读取 SOCKS5 响应失败: %w", err)
	}
	if head[1] != 0x00 {
		return nil, fmt.Errorf("SOCKS5 连接被拒绝: %s", socks5Reason(head[1]))
	}
	// Drain the bound address so the stream is positioned at the payload.
	switch head[3] {
	case 0x01:
		_, _ = io.CopyN(io.Discard, reader, 4+2)
	case 0x04:
		_, _ = io.CopyN(io.Discard, reader, 16+2)
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(reader, lenBuf); err != nil {
			return nil, fmt.Errorf("读取 SOCKS5 绑定地址失败: %w", err)
		}
		_, _ = io.CopyN(io.Discard, reader, int64(lenBuf[0])+2)
	}
	return reader, nil
}

// socks5Auth performs RFC 1929 username/password authentication.
func socks5Auth(conn net.Conn, reader *bufio.Reader, username, password string) error {
	if len(username) > 255 || len(password) > 255 {
		return errors.New("认证信息过长")
	}
	buf := make([]byte, 0, 3+len(username)+len(password))
	buf = append(buf, 0x01, byte(len(username)))
	buf = append(buf, username...)
	buf = append(buf, byte(len(password)))
	buf = append(buf, password...)
	if _, err := conn.Write(buf); err != nil {
		return fmt.Errorf("SOCKS5 认证写入失败: %w", err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(reader, reply); err != nil {
		return fmt.Errorf("SOCKS5 认证响应读取失败: %w", err)
	}
	if reply[1] != 0x00 {
		return ErrAuth
	}
	return nil
}

func socks5Reason(code byte) string {
	switch code {
	case 0x01:
		return "通用服务器故障"
	case 0x02:
		return "规则不允许连接"
	case 0x03:
		return "网络不可达"
	case 0x04:
		return "主机不可达"
	case 0x05:
		return "连接被拒绝"
	case 0x06:
		return "TTL 超时"
	case 0x07:
		return "不支持的命令"
	case 0x08:
		return "不支持的地址类型"
	default:
		return "未知错误"
	}
}

// connect establishes the TCP connection to the upstream proxy itself.
func (d *Dialer) connect(ctx context.Context, network string) (net.Conn, error) {
	address := net.JoinHostPort(d.Server, strconv.Itoa(d.Port))
	dialer := &net.Dialer{Timeout: d.Timeout}
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, fmt.Errorf("连接上游 %s 失败: %w", address, err)
	}
	return conn, nil
}

// DefaultCheckURL is the exit-IP echo service used when the workspace has no
// check address of its own.
const DefaultCheckURL = "http://api.ipify.org?format=json"

// CheckTarget is one address the exit-IP probe may be sent to.
type CheckTarget struct {
	// Address is the host:port the probe connects to.
	Address string
	// Host is the value of the Host header.
	Host string
	// Path is the request path, including the query string.
	Path string
}

// ParseCheckURL turns a configured check address into a probe target.
//
// The address is what the operator wants the probe to hit — their own echo
// service, a mirror of the public one, or anything else that answers with the
// exit IP. An unusable value yields no target, and the caller falls back to
// the built-in list.
func ParseCheckURL(raw string) (CheckTarget, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return CheckTarget{}, false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return CheckTarget{}, false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return CheckTarget{}, false
	}
	host := parsed.Hostname()
	port := parsed.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	path := parsed.RequestURI()
	if path == "" {
		path = "/"
	}
	return CheckTarget{Address: net.JoinHostPort(host, port), Host: parsed.Host, Path: path}, true
}

// defaultCheckTargets is the fallback list of echo services.
func defaultCheckTargets() []CheckTarget {
	return []CheckTarget{
		{Address: "api.ipify.org:80", Host: "api.ipify.org", Path: "/?format=json"},
		{Address: "ifconfig.me:80", Host: "ifconfig.me", Path: "/"},
	}
}

// Check verifies the upstream can reach an IP echo service, returning latency
// and the observed exit IP.
//
// The address to probe is given as a list of targets, most preferred first.
// A caller without a configured address gets the built-in echo services.
func (d *Dialer) Check(ctx context.Context) (latency time.Duration, exitIP string, err error) {
	return d.CheckTargets(ctx, nil)
}

// CheckTargets verifies the upstream can reach one of the given targets.
//
// The first target that answers with an IP wins. When the list is empty the
// built-in echo services are used.
func (d *Dialer) CheckTargets(ctx context.Context, targets []CheckTarget) (latency time.Duration, exitIP string, err error) {
	start := time.Now()
	if len(targets) == 0 {
		targets = defaultCheckTargets()
	}
	var lastErr error
	// The whole probe gets one budget that is shared by the targets. Without
	// this the two attempts could add up to twice the requested timeout, and
	// the caller would wait long enough for a reverse proxy in front of the
	// workspace to drop the request before the answer arrives.
	total := d.Timeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < total {
			total = remaining
		}
	}
	if total <= 0 {
		return 0, "", context.DeadlineExceeded
	}
	deadline := time.Now().Add(total)
	for _, target := range targets {
		// The remaining budget of the call is shared by the targets, so that
		// a probe never runs twice as long as the caller asked for. The
		// deadline is taken from the caller's context, so a target that
		// starts late cannot extend the total probe time either.
		budget := d.Timeout
		if remaining := time.Until(deadline); remaining <= 0 {
			if lastErr == nil {
				lastErr = context.DeadlineExceeded
			}
			break
		} else if remaining < budget {
			budget = remaining
		}
		probeCtx, cancel := context.WithTimeout(ctx, budget)
		conn, err := d.Dial(probeCtx, "tcp", target.Address)
		cancel()
		if err != nil {
			lastErr = err
			continue
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(budget))
		req := "GET " + target.Path + " HTTP/1.1\r\nHost: " + target.Host + "\r\nUser-Agent: UnicornProxy\r\nConnection: close\r\n\r\n"
		if _, err := io.WriteString(conn, req); err != nil {
			lastErr = err
			continue
		}
		data, err := io.ReadAll(io.LimitReader(conn, 4096))
		if err != nil {
			lastErr = err
			continue
		}
		ip := extractIP(string(data))
		if ip == "" {
			lastErr = errors.New("未获取到出口 IP")
			continue
		}
		return time.Since(start), ip, nil
	}
	if lastErr == nil {
		lastErr = errors.New("检测失败")
	}
	return 0, "", lastErr
}

// extractIP pulls an IPv4/IPv6 address out of an HTTP response body.
func extractIP(body string) string {
	if idx := strings.Index(body, "\r\n\r\n"); idx >= 0 {
		body = body[idx+4:]
	}
	body = strings.TrimSpace(body)
	if len(body) > 0 && body[0] == '{' {
		// `{"ip":"1.2.3.4"}` — the value starts after the colon that follows
		// the closing quote of the key.
		if start := strings.Index(body, "\"ip\""); start >= 0 {
			rest := body[start+4:]
			if colon := strings.Index(rest, ":"); colon >= 0 {
				rest = strings.TrimSpace(rest[colon+1:])
				rest = strings.TrimPrefix(rest, "\"")
				if end := strings.IndexAny(rest, "\",}"); end >= 0 {
					rest = rest[:end]
				}
				if ip := net.ParseIP(strings.TrimSpace(rest)); ip != nil {
					return ip.String()
				}
			}
		}
	}
	fields := strings.Fields(body)
	if len(fields) > 0 {
		if ip := net.ParseIP(fields[0]); ip != nil {
			return ip.String()
		}
	}
	for _, field := range fields {
		if ip := net.ParseIP(field); ip != nil {
			return ip.String()
		}
	}
	return ""
}

// ParseURL builds a dialer from a proxy URL such as socks5://user:pass@host:port.
func ParseURL(raw string, timeout time.Duration) (*Dialer, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("代理地址无效: %w", err)
	}
	kind := strings.ToLower(parsed.Scheme)
	switch kind {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, fmt.Errorf("不支持的代理协议: %s", parsed.Scheme)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		return nil, fmt.Errorf("代理端口无效: %w", err)
	}
	d := New(kind, parsed.Hostname(), port, "", "", timeout)
	if parsed.User != nil {
		d.Username = parsed.User.Username()
		d.Password, _ = parsed.User.Password()
	}
	return d, nil
}
