package upstream

import (
	"context"
	"net"
	"testing"
	"time"
)

// TestHandshakeSharesBudgetWithConnect makes sure the handshake with the
// upstream proxy does not get a fresh full timeout.
//
// The connection phase and the handshake phase are two steps of one probe.
// Giving the handshake a second full budget lets the two add up, and a probe
// that was given six seconds can then take twice as long — long enough for
// the gateway in front of the workspace to drop the request before the answer
// arrives.
func TestHandshakeSharesBudgetWithConnect(t *testing.T) {
	// The upstream accepts the connection and then stays silent, so the
	// probe runs into the deadline while it waits for the CONNECT answer.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			// Hold the connection open without answering.
			go func(c net.Conn) {
				buf := make([]byte, 256)
				_ = c.SetReadDeadline(time.Now().Add(30 * time.Second))
				_, _ = c.Read(buf)
			}(conn)
		}
	}()

	dialer := New("http", "127.0.0.1", listener.Addr().(*net.TCPAddr).Port, "", "", 3*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	start := time.Now()
	_, err = dialer.Dial(ctx, "tcp", "example.com:80")
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected the silent upstream to fail the handshake")
	}
	// The whole probe may take the budget once, plus a small margin for the
	// scheduling of the two phases. A handshake with a fresh timeout would
	// need roughly twice the budget.
	if elapsed > 5*time.Second {
		t.Fatalf("probe took %s, which is more than the 3s budget plus a margin", elapsed)
	}
}

// TestHandshakeDeadlineUsesContext checks that the deadline of the handshake
// is taken from the caller's context, not from the dialer's own timeout.
func TestHandshakeDeadlineUsesContext(t *testing.T) {
	dialer := New("http", "127.0.0.1", 1, "", "", 30*time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	deadline := dialer.handshakeDeadline(ctx)
	// The context has about two seconds left; the dialer would allow thirty.
	if remaining := time.Until(deadline); remaining > 3*time.Second {
		t.Fatalf("handshake deadline is %s away, but the context only allows about 2s", remaining)
	}
	if remaining := time.Until(deadline); remaining <= 0 {
		t.Fatalf("handshake deadline is already in the past")
	}
}
