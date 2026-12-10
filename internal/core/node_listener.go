package core

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// NodeListener serves one server node.
//
// A server node is a proxy entry point of its own: it carries the node's own
// credentials and forwards straight to the target, without an upstream proxy
// in between. The node is the exit of the current server.
type NodeListener struct {
	// Username and Password are the credentials a client has to present.
	Username string
	Password string
	// Timeout bounds the handshake and the idle time of a connection.
	Timeout time.Duration

	listener net.Listener
	closed   bool
	mu       sync.Mutex
	wg       sync.WaitGroup

	active     int64
	total      int64
	bytesTotal int64
}

// NewNodeListener creates a node listener.
func NewNodeListener(username, password string, timeout time.Duration) *NodeListener {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &NodeListener{Username: username, Password: password, Timeout: timeout}
}

// Listen binds the node to the given address.
func (n *NodeListener) Listen(host string, port int) error {
	address := net.JoinHostPort(host, fmt.Sprint(port))
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("监听服务器节点端口 %s 失败: %w", address, err)
	}
	n.mu.Lock()
	n.listener = ln
	n.closed = false
	n.mu.Unlock()
	n.wg.Add(1)
	go n.acceptLoop(ln)
	return nil
}

// Port reports the port the node listens on.
func (n *NodeListener) Port() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.listener == nil {
		return 0
	}
	return n.listener.Addr().(*net.TCPAddr).Port
}

// Close stops the listener.
func (n *NodeListener) Close() error {
	n.mu.Lock()
	if n.closed {
		n.mu.Unlock()
		return nil
	}
	n.closed = true
	ln := n.listener
	n.listener = nil
	n.mu.Unlock()
	if ln != nil {
		ln.Close()
	}
	done := make(chan struct{})
	go func() {
		n.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	return nil
}

// Stats reports the counters of the node.
func (n *NodeListener) Stats() (active, total, bytes int64) {
	return atomic.LoadInt64(&n.active), atomic.LoadInt64(&n.total), atomic.LoadInt64(&n.bytesTotal)
}

// acceptLoop takes the connections until the listener closes.
func (n *NodeListener) acceptLoop(ln net.Listener) {
	defer n.wg.Done()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		atomic.AddInt64(&n.total, 1)
		n.wg.Add(1)
		go func() {
			defer n.wg.Done()
			atomic.AddInt64(&n.active, 1)
			defer atomic.AddInt64(&n.active, -1)
			n.handle(conn)
		}()
	}
}

// handle dispatches a connection to the HTTP or the SOCKS5 handler.
func (n *NodeListener) handle(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	first, err := br.Peek(1)
	if err != nil {
		return
	}
	if first[0] == 0x05 {
		n.handleSOCKS5(conn, br)
		return
	}
	n.handleHTTP(conn, br)
}

// authenticate checks the credentials of a client.
func (n *NodeListener) authenticate(username, password string) bool {
	return username == n.Username && password == n.Password
}

// handleHTTP serves an HTTP proxy client of the node.
func (n *NodeListener) handleHTTP(conn net.Conn, br *bufio.Reader) {
	_ = conn.SetDeadline(time.Now().Add(n.Timeout))
	request, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	request.Close = true
	username, password, hasAuth := proxyBasicAuth(request)
	if !hasAuth || !n.authenticate(username, password) {
		writeHTTPError(conn, http.StatusProxyAuthRequired, "Proxy authentication required")
		return
	}
	target := request.Host
	if !strings.Contains(target, ":") {
		target = net.JoinHostPort(target, "80")
	}
	_ = conn.SetDeadline(time.Time{})

	if request.Method == http.MethodConnect {
		upstreamConn, err := net.DialTimeout("tcp", target, n.Timeout)
		if err != nil {
			writeHTTPError(conn, http.StatusBadGateway, "Upstream unavailable")
			return
		}
		defer upstreamConn.Close()
		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection established\r\nProxy-Agent: UnicornProxy\r\n\r\n")
		n.pipe(conn, br, upstreamConn)
		return
	}

	// Plain HTTP proxying: the request keeps its absolute URI and goes to
	// the target as is.
	upstreamConn, err := net.DialTimeout("tcp", target, n.Timeout)
	if err != nil {
		writeHTTPError(conn, http.StatusBadGateway, "Upstream unavailable")
		return
	}
	defer upstreamConn.Close()
	if err := writeAbsoluteRequest(upstreamConn, request); err != nil {
		return
	}
	n.pipe(conn, br, upstreamConn)
}

// handleSOCKS5 serves a SOCKS5 client of the node.
func (n *NodeListener) handleSOCKS5(conn net.Conn, br *bufio.Reader) {
	_ = conn.SetDeadline(time.Now().Add(n.Timeout))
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
	if !n.authenticate(string(userBuf), string(passBuf)) {
		_, _ = conn.Write([]byte{0x01, 0x02})
		return
	}
	if _, err := conn.Write([]byte{0x01, 0x00}); err != nil {
		return
	}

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
	upstreamConn, err := net.DialTimeout("tcp", target, n.Timeout)
	if err != nil {
		_, _ = conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstreamConn.Close()
	if _, err := conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}
	n.pipe(conn, br, upstreamConn)
}

// pipe copies the bytes in both directions and counts them.
func (n *NodeListener) pipe(client net.Conn, clientBuf *bufio.Reader, upstream net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		written, _ := io.Copy(upstream, clientBuf)
		atomic.AddInt64(&n.bytesTotal, written)
		closeWrite(upstream)
	}()
	go func() {
		defer wg.Done()
		written, _ := io.Copy(client, upstream)
		atomic.AddInt64(&n.bytesTotal, written)
		closeWrite(client)
	}()
	wg.Wait()
}

// proxyBasicAuth reads the credentials of an HTTP proxy request.
func proxyBasicAuth(request *http.Request) (string, string, bool) {
	header := request.Header.Get("Proxy-Authorization")
	if header == "" {
		return "", "", false
	}
	const prefix = "Basic "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", "", false
	}
	decoded, err := base64Decode(strings.TrimSpace(header[len(prefix):]))
	if err != nil {
		return "", "", false
	}
	username, password, found := strings.Cut(string(decoded), ":")
	if !found {
		return "", "", false
	}
	return username, password, true
}

// base64Decode decodes a standard base64 string.
func base64Decode(text string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(text)
}
