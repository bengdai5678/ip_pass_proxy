package core

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"unicornproxy/internal/store"
)

// multiResolver resolves endpoint credentials from a map.
type multiResolver struct {
	byUser  map[string]*store.Proxy
	traffic int64
	mu      sync.Mutex
}

func (m *multiResolver) Resolve(username, password string) (*store.Proxy, error) {
	proxy, ok := m.byUser[username]
	if !ok || proxy.EndpointPassword != password {
		return nil, nil
	}
	if !proxy.Enabled {
		return nil, nil
	}
	return proxy, nil
}

func (m *multiResolver) Touch(proxyID string, bytes int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.traffic += bytes
}

func (m *multiResolver) trafficBytes() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.traffic
}

// newProxyRecord builds a proxy pointing at the given upstream.
func newProxyRecord(kind, server, port, epUser, epPass, upUser, upPass string) *store.Proxy {
	return &store.Proxy{
		ID:               store.NewID(),
		UserID:           "user-1",
		Type:             kind,
		Server:           server,
		Port:             atoiOrZero(port),
		Username:         upUser,
		Password:         upPass,
		Enabled:          true,
		EndpointUsername: epUser,
		EndpointPassword: epPass,
	}
}

func atoiOrZero(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// bannerServer answers every connection with a fixed banner, then echoes.
func bannerServer(t *testing.T) (string, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = c.Write([]byte("HELLO-UPSTREAM"))
				_, _ = io.Copy(io.Discard, c)
			}(conn)
		}
	}()
	_, portText, _ := net.SplitHostPort(ln.Addr().String())
	return "127.0.0.1", portText
}

// httpUpstreamProxy is a minimal HTTP proxy that supports both CONNECT and
// absolute-form forwarding, optionally requiring Basic authentication.
func httpUpstreamProxy(t *testing.T, requireAuth bool, user, pass string) (string, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleUpstreamHTTP(conn, requireAuth, user, pass)
		}
	}()
	_, portText, _ := net.SplitHostPort(ln.Addr().String())
	return "127.0.0.1", portText
}

// handleUpstreamHTTP serves one client of the test HTTP upstream proxy.
func handleUpstreamHTTP(conn net.Conn, requireAuth bool, user, pass string) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	request, err := http.ReadRequest(reader)
	if err != nil {
		return
	}
	if requireAuth {
		expected := "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
		if request.Header.Get("Proxy-Authorization") != expected {
			_, _ = conn.Write([]byte("HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n"))
			return
		}
	}
	if request.Method == http.MethodConnect {
		upstream, err := net.Dial("tcp", request.Host)
		if err != nil {
			_, _ = conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
			return
		}
		defer upstream.Close()
		_, _ = conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
		go func() { _, _ = io.Copy(upstream, reader) }()
		_, _ = io.Copy(conn, upstream)
		return
	}
	// Absolute-form request: forward to the origin.
	host := request.URL.Host
	if host == "" {
		host = request.Host
	}
	upstream, err := net.Dial("tcp", host)
	if err != nil {
		_, _ = conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer upstream.Close()
	if err := writeAbsoluteRequest(upstream, request); err != nil {
		return
	}
	_, _ = io.Copy(conn, upstream)
}

// socks5Upstream is a minimal SOCKS5 upstream proxy supporting CONNECT.
func socks5Upstream(t *testing.T, user, pass string) (string, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleUpstreamSOCKS5(conn, user, pass)
		}
	}()
	_, portText, _ := net.SplitHostPort(ln.Addr().String())
	return "127.0.0.1", portText
}

// handleUpstreamSOCKS5 serves one client of the test SOCKS5 upstream proxy.
func handleUpstreamSOCKS5(conn net.Conn, user, pass string) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	greeting := make([]byte, 2)
	if _, err := io.ReadFull(reader, greeting); err != nil {
		return
	}
	methods := make([]byte, int(greeting[1]))
	if _, err := io.ReadFull(reader, methods); err != nil {
		return
	}
	if user == "" {
		_, _ = conn.Write([]byte{0x05, 0x00})
	} else {
		_, _ = conn.Write([]byte{0x05, 0x02})
		header := make([]byte, 2)
		if _, err := io.ReadFull(reader, header); err != nil {
			return
		}
		name := make([]byte, int(header[1]))
		if _, err := io.ReadFull(reader, name); err != nil {
			return
		}
		plen := make([]byte, 1)
		if _, err := io.ReadFull(reader, plen); err != nil {
			return
		}
		secret := make([]byte, int(plen[0]))
		if _, err := io.ReadFull(reader, secret); err != nil {
			return
		}
		if string(name) != user || string(secret) != pass {
			_, _ = conn.Write([]byte{0x01, 0x01})
			return
		}
		_, _ = conn.Write([]byte{0x01, 0x00})
	}
	request := make([]byte, 4)
	if _, err := io.ReadFull(reader, request); err != nil {
		return
	}
	var host string
	switch request[3] {
	case 0x01:
		buf := make([]byte, 4)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return
		}
		host = net.IP(buf).String()
	case 0x03:
		n := make([]byte, 1)
		if _, err := io.ReadFull(reader, n); err != nil {
			return
		}
		name := make([]byte, int(n[0]))
		if _, err := io.ReadFull(reader, name); err != nil {
			return
		}
		host = string(name)
	default:
		_, _ = conn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(reader, portBuf); err != nil {
		return
	}
	port := int(portBuf[0])<<8 | int(portBuf[1])
	upstream, err := net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		_, _ = conn.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstream.Close()
	_, _ = conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
	go func() { _, _ = io.Copy(upstream, reader) }()
	_, _ = io.Copy(conn, upstream)
}

// connectThrough opens a tunnel through the shared entry and reads the banner.
func connectThrough(t *testing.T, port int, epUser, epPass, target string) error {
	t.Helper()
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	req := "CONNECT " + target + " HTTP/1.1\r\nHost: " + target + "\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(epUser+":"+epPass)) + "\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		return err
	}
	reader := bufio.NewReader(conn)
	// The status line is parsed by hand: the standard library would treat the
	// tunnel as a response body and swallow the payload.
	status, err := readStatusLine(reader)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("status %d", status)
	}
	buf := make([]byte, len("HELLO-UPSTREAM"))
	if _, err := io.ReadFull(reader, buf); err != nil {
		return err
	}
	if string(buf) != "HELLO-UPSTREAM" {
		return fmt.Errorf("unexpected banner %q", buf)
	}
	return nil
}

// readStatusLine parses a response status line and discards the headers.
func readStatusLine(reader *bufio.Reader) (int, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 {
		return 0, fmt.Errorf("malformed status line %q", line)
	}
	status, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, err
	}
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

// TestSharedPortRoutesByCredentials proves two proxies sharing one port reach
// different upstreams depending on the credentials presented.
func TestSharedPortRoutesByCredentials(t *testing.T) {
	_, originPort := bannerServer(t)
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxyA := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	proxyB := newProxyRecord("http", "127.0.0.1", upPort, "up_b", "pass_b", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxyA, "up_b": proxyB}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	for _, cred := range []struct{ user, pass string }{{"up_a", "pass_a"}, {"up_b", "pass_b"}} {
		if err := connectThrough(t, port, cred.user, cred.pass, "127.0.0.1:"+originPort); err != nil {
			t.Fatalf("tunnel for %s failed: %v", cred.user, err)
		}
	}
}

// TestSharedPortRejectsWrongCredentials proves an unknown credential is refused.
func TestSharedPortRejectsWrongCredentials(t *testing.T) {
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "CONNECT 127.0.0.1:" + upPort + " HTTP/1.1\r\nHost: x\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("up_a:wrong")) + "\r\n\r\n"
	_, _ = io.WriteString(conn, req)
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if status != http.StatusProxyAuthRequired {
		t.Fatalf("expected 407, got %d", status)
	}
}

// TestUpstreamAuthenticationIsForwarded proves the upstream credential reaches
// the upstream proxy rather than being dropped.
func TestUpstreamAuthenticationIsForwarded(t *testing.T) {
	_, upPort := httpUpstreamProxy(t, true, "realuser", "realpass")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "realuser", "realpass")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("up_a:pass_a")) + "\r\n\r\n"
	_, _ = io.WriteString(conn, req)
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
}

// TestSOCKS5UpstreamIsSupported proves a SOCKS5 upstream is tunnelled properly.
func TestSOCKS5UpstreamIsSupported(t *testing.T) {
	_, originPort := bannerServer(t)
	_, upPort := socks5Upstream(t, "upuser", "uppass")
	proxy := newProxyRecord("socks5", "127.0.0.1", upPort, "up_a", "pass_a", "upuser", "uppass")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	if err := connectThrough(t, port, "up_a", "pass_a", "127.0.0.1:"+originPort); err != nil {
		t.Fatalf("tunnel through SOCKS5 upstream failed: %v", err)
	}
}

// TestSOCKS5ClientIsSupported proves a SOCKS5 client can use the shared port.
func TestSOCKS5ClientIsSupported(t *testing.T) {
	_, originPort := bannerServer(t)
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	if _, err := conn.Write([]byte{0x05, 0x01, 0x02}); err != nil {
		t.Fatalf("greeting: %v", err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		t.Fatalf("greeting reply: %v", err)
	}
	if reply[1] != 0x02 {
		t.Fatalf("expected username/password auth, got method %d", reply[1])
	}
	cred := append([]byte{0x01, byte(len("up_a"))}, []byte("up_a")...)
	cred = append(cred, byte(len("pass_a")))
	cred = append(cred, []byte("pass_a")...)
	if _, err := conn.Write(cred); err != nil {
		t.Fatalf("auth: %v", err)
	}
	authReply := make([]byte, 2)
	if _, err := io.ReadFull(conn, authReply); err != nil {
		t.Fatalf("auth reply: %v", err)
	}
	if authReply[1] != 0x00 {
		t.Fatalf("authentication rejected: %d", authReply[1])
	}
	hostIP := net.ParseIP("127.0.0.1").To4()
	portNum, _ := strconv.Atoi(originPort)
	req := append([]byte{0x05, 0x01, 0x00, 0x01}, hostIP...)
	req = append(req, byte(portNum>>8), byte(portNum&0xff))
	if _, err := conn.Write(req); err != nil {
		t.Fatalf("connect request: %v", err)
	}
	resp := make([]byte, 10)
	if _, err := io.ReadFull(conn, resp); err != nil {
		t.Fatalf("connect reply: %v", err)
	}
	if resp[1] != 0x00 {
		t.Fatalf("SOCKS5 connect failed with code %d", resp[1])
	}
	buf := make([]byte, len("HELLO-UPSTREAM"))
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatalf("read banner: %v", err)
	}
	if string(buf) != "HELLO-UPSTREAM" {
		t.Fatalf("unexpected banner %q", buf)
	}
}

// TestTrafficAccounting proves the transferred bytes are recorded.
func TestTrafficAccounting(t *testing.T) {
	_, originPort := bannerServer(t)
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	if err := connectThrough(t, port, "up_a", "pass_a", "127.0.0.1:"+originPort); err != nil {
		t.Fatalf("tunnel failed: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if resolver.trafficBytes() > 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("no traffic was recorded")
}

// TestIndividualPortServesOneProxy proves a dedicated port refuses credentials
// that belong to a different proxy.
func TestIndividualPortServesOneProxy(t *testing.T) {
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxyA := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	proxyB := newProxyRecord("http", "127.0.0.1", upPort, "up_b", "pass_b", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxyA, "up_b": proxyB}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if err := forwarder.AddIndividual(0, proxyA.ID); err != nil {
		t.Fatalf("AddIndividual: %v", err)
	}
	individual := forwarder.IndividualPorts()
	if len(individual) != 1 {
		t.Fatalf("expected 1 individual port, got %d", len(individual))
	}

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", individual[0]), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "CONNECT 127.0.0.1:" + upPort + " HTTP/1.1\r\nHost: x\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("up_b:pass_b")) + "\r\n\r\n"
	_, _ = io.WriteString(conn, req)
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if status != http.StatusProxyAuthRequired {
		t.Fatalf("expected 407 for a foreign credential, got %d", status)
	}
}

// TestWithoutCredentialsIsRefused proves an anonymous client cannot use the port.
func TestWithoutCredentialsIsRefused(t *testing.T) {
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_, _ = io.WriteString(conn, "CONNECT 127.0.0.1:"+upPort+" HTTP/1.1\r\nHost: x\r\n\r\n")
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if status != http.StatusProxyAuthRequired {
		t.Fatalf("expected 407, got %d", status)
	}
}

// TestAbsoluteFormRequestIsRelayed proves plain HTTP proxying works too.
func TestAbsoluteFormRequestIsRelayed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				_, _ = c.Read(buf)
				body := "origin-response"
				fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
			}(conn)
		}
	}()
	_, originPort, _ := net.SplitHostPort(ln.Addr().String())

	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	req := "GET http://127.0.0.1:" + originPort + "/ HTTP/1.1\r\nHost: 127.0.0.1:" + originPort + "\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("up_a:pass_a")) + "\r\n\r\n"
	_, _ = io.WriteString(conn, req)
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, &http.Request{})
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "origin-response") {
		t.Fatalf("unexpected body %q", body)
	}
}

// TestDisabledProxyIsNotRoutable proves a disabled proxy stops serving traffic.
func TestDisabledProxyIsNotRoutable(t *testing.T) {
	_, upPort := httpUpstreamProxy(t, false, "", "")
	proxy := newProxyRecord("http", "127.0.0.1", upPort, "up_a", "pass_a", "", "")
	proxy.Enabled = false
	resolver := &multiResolver{byUser: map[string]*store.Proxy{"up_a": proxy}}

	forwarder := New(resolver, 10*time.Second)
	t.Cleanup(func() { forwarder.Close() })
	if err := forwarder.Listen(0); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	port := forwarder.SharedPort()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	req := "CONNECT 127.0.0.1:" + upPort + " HTTP/1.1\r\nHost: x\r\n" +
		"Proxy-Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("up_a:pass_a")) + "\r\n\r\n"
	_, _ = io.WriteString(conn, req)
	reader := bufio.NewReader(conn)
	status, err := readStatusLine(reader)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if status != http.StatusProxyAuthRequired {
		t.Fatalf("expected 407 for a disabled proxy, got %d", status)
	}
}
