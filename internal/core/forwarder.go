// Package core implements the shared proxy entry point.
//
// One listener accepts both HTTP and SOCKS5 clients. The client authenticates
// with the endpoint credentials issued for a specific imported proxy, and the
// core routes that connection to that proxy's own upstream. Many proxies
// therefore share a single public port while keeping separate identities.
package core

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"unicornproxy/internal/store"
	"unicornproxy/internal/upstream"
)

// Resolver looks up the routing target for an endpoint credential.
type Resolver interface {
	// Resolve returns the upstream to route to, or nil when the credential is
	// unknown or the proxy is disabled.
	Resolve(endpointUsername, endpointPassword string) (*store.Proxy, error)
	// Touch records traffic for the proxy.
	Touch(proxyID string, bytes int64)
}

// Router decides which relay node carries a new connection.
//
// A router that is not set means that every connection reaches the upstream
// proxy directly.
type Router interface {
	// Route returns the relay node that carries a new connection.
	Route(ctx context.Context) (*Chain, error)
}

// Chain names the relay node that carries a connection.
type Chain struct {
	// Bridge is the relay node. It is nil in the direct mode.
	Bridge *store.Bridge
}

// Stats exposes live counters for the dashboard.
type Stats struct {
	ActiveConnections int64
	TotalConnections  int64
}

// ErrPortTaken reports that the port is already served by another proxy.
var ErrPortTaken = errors.New("端口已被占用")

// Forwarder serves the shared and individual proxy entry points.
type Forwarder struct {
	resolver Resolver
	timeout  time.Duration
	// touch is called when a dedicated port takes a connection, so that the
	// owner can record the activity on it.
	touch func(port int)
	// router decides which relay node carries a new connection. It is nil
	// when every connection reaches the upstream proxy directly.
	router Router

	mu         sync.Mutex
	listener   net.Listener
	individual map[int]*individualListener
	closed     bool
	wg         sync.WaitGroup
	// lastError holds the message of the most recent failure of the
	// forwarder, so that the workspace can show why the last connection
	// failed. An empty string means that nothing has failed yet.
	lastError string

	active int64
	total  int64
}

// SetTouchHandler registers the callback that records the activity on a
// dedicated port.
func (f *Forwarder) SetTouchHandler(fn func(port int)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.touch = fn
}

// SetRouter registers the relay router.
func (f *Forwarder) SetRouter(router Router) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.router = router
}

// New creates a forwarder bound to a resolver.
func New(resolver Resolver, timeout time.Duration) *Forwarder {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Forwarder{resolver: resolver, timeout: timeout, individual: map[int]*individualListener{}}
}

// Stats returns the current connection counters.
func (f *Forwarder) Stats() Stats {
	return Stats{ActiveConnections: atomic.LoadInt64(&f.active), TotalConnections: atomic.LoadInt64(&f.total)}
}

// recordError remembers the most recent failure of the forwarder.
//
// The message is shown in the shared core card, so that the administrator
// can read why the last connection or the last listener failed.
func (f *Forwarder) recordError(err error) {
	if err == nil {
		return
	}
	f.mu.Lock()
	f.lastError = err.Error()
	f.mu.Unlock()
}

// LastError returns the message of the most recent failure of the forwarder.
//
// The string is empty when nothing has failed since the core was started.
func (f *Forwarder) LastError() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastError
}

// Listen starts the shared entry point on the given port.
//
// A core that was stopped through Close can be started again: the listener
// is bound first, and only a successful bind reopens the forwarder.
func (f *Forwarder) Listen(port int) error {
	ln, err := f.listen("", port)
	if err != nil {
		f.recordError(err)
		return err
	}
	f.mu.Lock()
	f.listener = ln
	f.closed = false
	f.lastError = ""
	f.mu.Unlock()
	f.wg.Add(1)
	go f.acceptLoop(ln, nil)
	return nil
}

// listen binds the shared entry point. An empty host listens on every
// interface, which is what a public deployment needs.
func (f *Forwarder) listen(host string, port int) (net.Listener, error) {
	address := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("监听共享端口 %s 失败: %w", address, err)
	}
	return ln, nil
}

// Rebind moves the shared entry point to another port and host.
//
// The new listener is bound before the old one is closed, so a port that
// cannot be taken leaves the running entry point untouched. The connections
// that are already established keep working: they are served by the old
// accept loop, which only stops accepting new ones.
func (f *Forwarder) Rebind(host string, port int) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("共享端口 %d 无效", port)
	}
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return errors.New("转发核心已停止")
	}
	old := f.listener
	current := 0
	currentHost := ""
	if old != nil {
		addr := old.Addr().(*net.TCPAddr)
		current = addr.Port
		currentHost = addr.IP.String()
	}
	f.mu.Unlock()

	if current == port && sameHost(currentHost, host) {
		return nil
	}

	// Moving the same port to another address cannot be done by binding the
	// new listener first: the old one still holds the port. The old listener
	// is therefore closed first, and the new one takes its place right after.
	samePort := current == port
	if samePort && old != nil {
		f.mu.Lock()
		f.listener = nil
		f.mu.Unlock()
		old.Close()
		old = nil
	}

	ln, err := f.listen(host, port)
	if err != nil {
		if samePort {
			// The entry point has to come back, even when the new address
			// cannot be taken.
			fallback, fallbackErr := f.listen(currentHost, port)
			if fallbackErr == nil {
				f.mu.Lock()
				f.listener = fallback
				f.mu.Unlock()
				f.wg.Add(1)
				go f.acceptLoop(fallback, nil)
			}
		}
		return err
	}
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		ln.Close()
		return errors.New("转发核心已停止")
	}
	f.listener = ln
	f.mu.Unlock()
	f.wg.Add(1)
	go f.acceptLoop(ln, nil)

	if old != nil {
		old.Close()
	}
	return nil
}

// sameHost reports whether a requested listen host is the one that is
// already bound. An empty bound address means every interface, which
// matches any request.
func sameHost(bound, requested string) bool {
	if bound == "" || requested == "" {
		return true
	}
	boundIP := net.ParseIP(bound)
	requestedIP := net.ParseIP(requested)
	if boundIP == nil || requestedIP == nil {
		return bound == requested
	}
	return boundIP.Equal(requestedIP) || boundIP.IsUnspecified() || requestedIP.IsUnspecified()
}

// SharedPort reports the port the shared entry point listens on.
func (f *Forwarder) SharedPort() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listener == nil {
		return 0
	}
	return f.listener.Addr().(*net.TCPAddr).Port
}

// SharedHost reports the address the shared entry point is bound to.
//
// A listener on every interface reports an empty address, so that it can be
// compared with the host the settings ask for.
func (f *Forwarder) SharedHost() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listener == nil {
		return ""
	}
	addr, ok := f.listener.Addr().(*net.TCPAddr)
	if !ok {
		return ""
	}
	if addr.IP == nil || addr.IP.IsUnspecified() {
		return ""
	}
	return addr.IP.String()
}

// AddIndividual opens a dedicated port bound to a single proxy.
func (f *Forwarder) AddIndividual(port int, proxyID string) error {
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return errors.New("转发核心已停止")
	}
	if entry, exists := f.individual[port]; exists {
		f.mu.Unlock()
		// The port may already be bound by this process under a different key.
		if entry.proxyID == proxyID {
			return nil
		}
		return fmt.Errorf("%w: %d", ErrPortTaken, port)
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		f.mu.Unlock()
		return fmt.Errorf("监听独立端口 %d 失败: %w", port, err)
	}
	actual := ln.Addr().(*net.TCPAddr).Port
	entry := &individualListener{port: actual, proxyID: proxyID, ln: ln}
	f.individual[actual] = entry
	f.mu.Unlock()
	f.wg.Add(1)
	go f.acceptLoop(ln, entry)
	return nil
}

// RemoveIndividual closes a dedicated port.
func (f *Forwarder) RemoveIndividual(port int) {
	f.mu.Lock()
	entry, ok := f.individual[port]
	delete(f.individual, port)
	f.mu.Unlock()
	if ok && entry != nil {
		entry.close()
	}
}

// IndividualPorts lists the open dedicated ports.
func (f *Forwarder) IndividualPorts() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]int, 0, len(f.individual))
	for port := range f.individual {
		out = append(out, port)
	}
	return out
}

// Close stops every listener and waits for the workers to finish.
//
// The core can be started again afterwards with Listen.
func (f *Forwarder) Close() error {
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return nil
	}
	f.closed = true
	ln := f.listener
	f.listener = nil
	entries := make([]*individualListener, 0, len(f.individual))
	for port, entry := range f.individual {
		entries = append(entries, entry)
		delete(f.individual, port)
	}
	f.mu.Unlock()

	if ln != nil {
		ln.Close()
	}
	for _, entry := range entries {
		entry.close()
	}
	// Wait for the accept loops, but never block forever on a stuck tunnel.
	done := make(chan struct{})
	go func() {
		f.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	return nil
}

// individualListener marks a port that serves exactly one proxy.
type individualListener struct {
	port    int
	proxyID string
	ln      net.Listener
	// active counts the connections that are currently running on the port.
	active int64
}

// ActiveConnections reports how many connections are running on a dedicated
// port. The workspace uses it to keep a busy port from being released.
func (f *Forwarder) ActiveConnections(port int) int64 {
	f.mu.Lock()
	entry, ok := f.individual[port]
	f.mu.Unlock()
	if !ok || entry == nil {
		return 0
	}
	return atomic.LoadInt64(&entry.active)
}

func (i *individualListener) close() {
	if i.ln != nil {
		i.ln.Close()
	}
}

// acceptLoop handles incoming connections until the listener closes.
// acceptLoop takes connections from a listener and hands them to the workers.
func (f *Forwarder) acceptLoop(ln net.Listener, entry *individualListener) {
	defer f.wg.Done()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		atomic.AddInt64(&f.total, 1)
		// A dedicated port records the activity, so that a port that is in
		// use is not reclaimed while it is busy.
		if entry != nil {
			f.mu.Lock()
			touch := f.touch
			f.mu.Unlock()
			if touch != nil {
				touch(entry.port)
			}
		}
		f.wg.Add(1)
		go func() {
			defer f.wg.Done()
			if entry != nil {
				atomic.AddInt64(&entry.active, 1)
				defer atomic.AddInt64(&entry.active, -1)
			}
			f.handle(conn, entry)
		}()
	}
}

// handle dispatches a connection to the HTTP or SOCKS5 protocol handler.
func (f *Forwarder) handle(conn net.Conn, entry *individualListener) {
	atomic.AddInt64(&f.active, 1)
	defer atomic.AddInt64(&f.active, -1)
	defer conn.Close()

	// Peek at the first byte to tell the two protocols apart.
	br := bufio.NewReader(conn)
	first, err := br.Peek(1)
	if err != nil {
		return
	}
	if first[0] == 0x05 {
		f.handleSOCKS5(conn, br, entry)
		return
	}
	f.handleHTTP(conn, br, entry)
}

// handleHTTP serves an HTTP proxy client, accepting CONNECT and absolute-form
// requests.
func (f *Forwarder) handleHTTP(conn net.Conn, br *bufio.Reader, entry *individualListener) {
	_ = conn.SetDeadline(time.Now().Add(f.timeout))
	request, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	// A keep-alive connection may carry further requests; force one-shot use
	// to keep the tunnel accounting simple.
	request.Close = true

	username, password, hasAuth := proxyAuthorization(request)
	target, ok := httpTarget(request)
	if !ok {
		writeHTTPError(conn, http.StatusBadRequest, "Unsupported request")
		return
	}

	proxy, err := f.authenticate(username, password, hasAuth, entry)
	if err != nil {
		f.recordError(err)
		writeHTTPError(conn, http.StatusProxyAuthRequired, "Proxy authentication required")
		return
	}
	if proxy == nil {
		writeHTTPError(conn, http.StatusProxyAuthRequired, "Proxy authentication failed")
		return
	}

	_ = conn.SetDeadline(time.Time{})

	if proxy.Type == "socks5" || proxy.Type == "socks5h" {
		// A SOCKS5 upstream tunnels to the origin, so both request forms work.
		upstreamConn, err := f.dialUpstream(context.Background(), proxy, target)
		if err != nil {
			f.recordError(err)
			writeHTTPError(conn, http.StatusBadGateway, "Upstream unavailable")
			return
		}
		defer upstreamConn.Close()
		if request.Method == http.MethodConnect {
			_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection established\r\nProxy-Agent: UnicornProxy\r\n\r\n")
		} else {
			if err := writeAbsoluteRequest(upstreamConn, request); err != nil {
				return
			}
		}
		f.pipe(conn, br, upstreamConn, proxy)
		return
	}

	// An HTTP upstream receives the CONNECT method for tunnelling.
	if request.Method == http.MethodConnect {
		upstreamConn, err := f.dialUpstream(context.Background(), proxy, target)
		if err != nil {
			f.recordError(err)
			writeHTTPError(conn, http.StatusBadGateway, "Upstream unavailable")
			return
		}
		defer upstreamConn.Close()
		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection established\r\nProxy-Agent: UnicornProxy\r\n\r\n")
		f.pipe(conn, br, upstreamConn, proxy)
		return
	}

	// Plain HTTP proxying: the request keeps its absolute URI and goes to the
	// upstream proxy as is.
	upstreamConn, err := f.dialUpstreamDirect(context.Background(), proxy)
	if err != nil {
		f.recordError(err)
		writeHTTPError(conn, http.StatusBadGateway, "Upstream unavailable")
		return
	}
	defer upstreamConn.Close()
	if proxy.Username != "" {
		credential := base64.StdEncoding.EncodeToString([]byte(proxy.Username + ":" + proxy.Password))
		request.Header.Set("Proxy-Authorization", "Basic "+credential)
	}
	if err := writeAbsoluteRequest(upstreamConn, request); err != nil {
		return
	}
	f.pipe(conn, br, upstreamConn, proxy)
}

// writeAbsoluteRequest forwards a request to an upstream proxy using the
// absolute-form request line that proxies expect.
func writeAbsoluteRequest(w io.Writer, request *http.Request) error {
	uri := request.URL.String()
	if !strings.Contains(uri, "://") {
		uri = "http://" + request.Host + request.URL.RequestURI()
	}
	var head strings.Builder
	head.WriteString(request.Method + " " + uri + " HTTP/1.1\r\n")
	for key, values := range request.Header {
		for _, value := range values {
			head.WriteString(key + ": " + value + "\r\n")
		}
	}
	head.WriteString("\r\n")
	if _, err := io.WriteString(w, head.String()); err != nil {
		return err
	}
	if request.Body != nil && request.ContentLength != 0 {
		if _, err := io.Copy(w, request.Body); err != nil {
			return err
		}
	}
	return nil
}

// handleSOCKS5 serves a SOCKS5 client using username/password authentication.
func (f *Forwarder) handleSOCKS5(conn net.Conn, br *bufio.Reader, entry *individualListener) {
	_ = conn.SetDeadline(time.Now().Add(f.timeout))

	header := make([]byte, 2)
	if _, err := io.ReadFull(br, header); err != nil {
		return
	}
	if header[0] != 0x05 {
		return
	}
	methods := make([]byte, int(header[1]))
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	if !contains(methods, 0x02) {
		_, _ = conn.Write([]byte{0x05, 0xff})
		return
	}
	if _, err := conn.Write([]byte{0x05, 0x02}); err != nil {
		return
	}

	// RFC 1929 username/password sub-negotiation.
	authHeader := make([]byte, 2)
	if _, err := io.ReadFull(br, authHeader); err != nil {
		return
	}
	if authHeader[0] != 0x01 {
		return
	}
	userBuf := make([]byte, int(authHeader[1]))
	if _, err := io.ReadFull(br, userBuf); err != nil {
		return
	}
	passLen := make([]byte, 1)
	if _, err := io.ReadFull(br, passLen); err != nil {
		return
	}
	passBuf := make([]byte, int(passLen[0]))
	if _, err := io.ReadFull(br, passBuf); err != nil {
		return
	}

	username, password := string(userBuf), string(passBuf)
	proxy, err := f.authenticate(username, password, true, entry)
	if err != nil {
		f.recordError(err)
		_, _ = conn.Write([]byte{0x01, 0x01})
		return
	}
	if proxy == nil {
		_, _ = conn.Write([]byte{0x01, 0x02})
		return
	}
	if _, err := conn.Write([]byte{0x01, 0x00}); err != nil {
		return
	}

	// CONNECT request.
	requestHead := make([]byte, 4)
	if _, err := io.ReadFull(br, requestHead); err != nil {
		return
	}
	if requestHead[0] != 0x05 || requestHead[1] != 0x01 {
		_, _ = conn.Write([]byte{0x05, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	var host string
	switch requestHead[3] {
	case 0x01:
		buf := make([]byte, 4)
		if _, err := io.ReadFull(br, buf); err != nil {
			return
		}
		host = net.IP(buf).String()
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(br, lenBuf); err != nil {
			return
		}
		nameBuf := make([]byte, int(lenBuf[0]))
		if _, err := io.ReadFull(br, nameBuf); err != nil {
			return
		}
		host = string(nameBuf)
	case 0x04:
		buf := make([]byte, 16)
		if _, err := io.ReadFull(br, buf); err != nil {
			return
		}
		host = net.IP(buf).String()
	default:
		_, _ = conn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(br, portBuf); err != nil {
		return
	}
	port := int(portBuf[0])<<8 | int(portBuf[1])
	target := net.JoinHostPort(host, fmt.Sprint(port))

	_ = conn.SetDeadline(time.Time{})
	upstreamConn, err := f.dialUpstream(context.Background(), proxy, target)
	if err != nil {
		f.recordError(err)
		_, _ = conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstreamConn.Close()

	if _, err := conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}
	f.pipe(conn, br, upstreamConn, proxy)
}

// dialUpstream opens the connection that reaches the upstream proxy.
//
// In the direct mode the connection goes straight to the upstream proxy. In
// the chained modes it goes through the relay node that the router picked,
// and the handshake with the upstream proxy runs over that connection.
func (f *Forwarder) dialUpstream(ctx context.Context, proxy *store.Proxy, target string) (net.Conn, error) {
	dialer := upstream.New(proxy.Type, proxy.Server, proxy.Port, proxy.Username, proxy.Password, f.timeout)
	f.mu.Lock()
	router := f.router
	f.mu.Unlock()
	if router == nil {
		return dialer.Dial(ctx, "tcp", target)
	}
	chain, err := router.Route(ctx)
	if err != nil {
		return nil, err
	}
	if chain == nil || chain.Bridge == nil {
		return dialer.Dial(ctx, "tcp", target)
	}
	bridge := chain.Bridge
	relayDialer := upstream.New(bridge.Type, bridge.Server, bridge.Port, bridge.Username, bridge.Password, f.timeout)
	// The first hop reaches the upstream proxy through the relay node: the
	// relay node is itself an upstream proxy, so the target of that hop is
	// the address of the upstream proxy.
	hopTarget := net.JoinHostPort(proxy.Server, strconv.Itoa(proxy.Port))
	conn, err := relayDialer.Dial(ctx, "tcp", hopTarget)
	if err != nil {
		return nil, fmt.Errorf("经中转节点 %s 连接失败: %w", bridge.Name, err)
	}
	// The upstream handshake now runs over the connection the relay opened.
	tunnel, err := dialer.DialOver(ctx, conn, target)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return tunnel, nil
}

// dialUpstreamDirect opens a plain connection to the upstream proxy without
// any handshake. It serves plain HTTP proxying, where the absolute-form
// request is forwarded as is.
func (f *Forwarder) dialUpstreamDirect(ctx context.Context, proxy *store.Proxy) (net.Conn, error) {
	dialer := upstream.New(proxy.Type, proxy.Server, proxy.Port, proxy.Username, proxy.Password, f.timeout)
	f.mu.Lock()
	router := f.router
	f.mu.Unlock()
	if router == nil {
		return dialer.DialDirect(ctx, "tcp")
	}
	chain, err := router.Route(ctx)
	if err != nil {
		return nil, err
	}
	if chain == nil || chain.Bridge == nil {
		return dialer.DialDirect(ctx, "tcp")
	}
	bridge := chain.Bridge
	relayDialer := upstream.New(bridge.Type, bridge.Server, bridge.Port, bridge.Username, bridge.Password, f.timeout)
	hopTarget := net.JoinHostPort(proxy.Server, strconv.Itoa(proxy.Port))
	return relayDialer.Dial(ctx, "tcp", hopTarget)
}

// authenticate resolves the client credential to an upstream proxy.
func (f *Forwarder) authenticate(username, password string, hasAuth bool, entry *individualListener) (*store.Proxy, error) {
	if entry != nil {
		// An individual port serves a single proxy; the credential still has to
		// match so that a leaked port cannot be used with foreign credentials.
		proxy, err := f.resolver.Resolve(username, password)
		if err != nil {
			return nil, err
		}
		if proxy == nil || proxy.ID != entry.proxyID {
			return nil, nil
		}
		return proxy, nil
	}
	if !hasAuth || username == "" {
		return nil, errors.New("缺少接入凭据")
	}
	return f.resolver.Resolve(username, password)
}

// pipe copies bytes in both directions and records the transferred volume.
//
// The tunnel is long lived, so the volume is flushed to the store while the
// tunnel runs instead of only after both directions finished.
func (f *Forwarder) pipe(client net.Conn, clientBuf *bufio.Reader, upstreamConn net.Conn, proxy *store.Proxy) {
	var total int64
	var reported int64

	done := make(chan struct{})
	if proxy != nil {
		go f.reportTraffic(proxy.ID, &total, &reported, done)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	// The counters add to the total as the bytes go by; io.Copy only reports
	// them once the whole direction finished, which never happens on a tunnel
	// that stays open.
	toUpstream := &countingConn{conn: upstreamConn, total: &total}
	toClient := &countingConn{conn: client, total: &total}
	go func() {
		defer wg.Done()
		_, _ = io.Copy(toUpstream, clientBuf)
		closeWrite(upstreamConn)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(toClient, upstreamConn)
		closeWrite(client)
	}()

	wg.Wait()
	close(done)
	if proxy != nil {
		f.flushTraffic(proxy.ID, &total, &reported)
	}
}

// countingConn counts the bytes written through it as they go by.
type countingConn struct {
	conn  net.Conn
	total *int64
}

func (c *countingConn) Write(p []byte) (int, error) {
	n, err := c.conn.Write(p)
	if n > 0 {
		atomic.AddInt64(c.total, int64(n))
	}
	return n, err
}

func (c *countingConn) Read(p []byte) (int, error) { return c.conn.Read(p) }

func (c *countingConn) Close() error { return c.conn.Close() }

func (c *countingConn) CloseWrite() error {
	type closeWriter interface{ CloseWrite() error }
	if cw, ok := c.conn.(closeWriter); ok {
		return cw.CloseWrite()
	}
	return nil
}

// reportTraffic flushes the running byte total to the store once per second
// until the tunnel ends.
func (f *Forwarder) reportTraffic(proxyID string, total, reported *int64, done <-chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			f.flushTraffic(proxyID, total, reported)
		}
	}
}

// flushTraffic records the bytes that were transferred since the last flush.
func (f *Forwarder) flushTraffic(proxyID string, total, reported *int64) {
	moved := atomic.LoadInt64(total) - atomic.LoadInt64(reported)
	if moved <= 0 {
		return
	}
	atomic.AddInt64(reported, moved)
	f.resolver.Touch(proxyID, moved)
}

// closeWrite half-closes the write side of a connection so the peer sees EOF.
func closeWrite(conn net.Conn) {
	type closeWriter interface{ CloseWrite() error }
	if cw, ok := conn.(closeWriter); ok {
		_ = cw.CloseWrite()
	}
}

// proxyAuthorization extracts the Basic credentials from a request.
func proxyAuthorization(request *http.Request) (string, string, bool) {
	header := request.Header.Get("Proxy-Authorization")
	if header == "" {
		return "", "", false
	}
	const prefix = "basic "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header[len(prefix):]))
	if err != nil {
		return "", "", false
	}
	username, password, found := strings.Cut(string(decoded), ":")
	if !found {
		return username, "", true
	}
	return username, password, true
}

// httpTarget derives the upstream target from the request.
func httpTarget(request *http.Request) (string, bool) {
	if request.Method == http.MethodConnect {
		return request.Host, request.Host != ""
	}
	if request.URL != nil && request.URL.Host != "" {
		port := request.URL.Port()
		if port == "" {
			port = "80"
		}
		return net.JoinHostPort(request.URL.Hostname(), port), true
	}
	return "", false
}

// writeHTTPError sends a plain error response to the client.
func writeHTTPError(conn net.Conn, status int, message string) {
	body := message
	_, _ = fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
		status, http.StatusText(status), len(body), body)
}

// contains reports whether the byte slice holds the value.
func contains(haystack []byte, needle byte) bool {
	for _, b := range haystack {
		if b == needle {
			return true
		}
	}
	return false
}
