package exporter

import (
	"strings"
	"testing"

	"unicornproxy/internal/store"
)

func proxy(id, epUser, epPass string, localPort *int) *store.Proxy {
	return &store.Proxy{
		ID:               id,
		EndpointUsername: epUser,
		EndpointPassword: epPass,
		LocalPort:        localPort,
	}
}

func port(n int) *int { return &n }

func TestRenderSharedMode(t *testing.T) {
	p := proxy("a", "up_x", "secret", nil)
	entry := Render(p, Options{Format: FormatURL, Protocol: ProtocolHTTP, Host: "1.2.3.4", Port: 18792})
	want := "http://up_x:secret@1.2.3.4:18792"
	if entry.Text != want {
		t.Fatalf("got %q, want %q", entry.Text, want)
	}
}

func TestRenderFormats(t *testing.T) {
	p := proxy("a", "up_x", "secret", nil)
	opts := Options{Host: "1.2.3.4", Port: 18792}
	cases := []struct {
		format Format
		want   string
	}{
		{FormatURL, "http://up_x:secret@1.2.3.4:18792"},
		{FormatText, "1.2.3.4:18792:up_x:secret"},
		{FormatUserPass, "up_x:secret@1.2.3.4:18792"},
		{FormatHostPass, "1.2.3.4:18792@up_x:secret"},
	}
	for _, tc := range cases {
		o := opts
		o.Format = tc.format
		if got := Render(p, o).Text; got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.format, got, tc.want)
		}
	}
}

func TestRenderProtocol(t *testing.T) {
	p := proxy("a", "up_x", "secret", nil)
	entry := Render(p, Options{Format: FormatURL, Protocol: ProtocolSOCKS5H, Host: "h", Port: 1})
	if !strings.HasPrefix(entry.Text, "socks5h://") {
		t.Fatalf("got %q", entry.Text)
	}
}

// TestRenderAllIndividualUsesEachOwnPort proves that the individual mode gives
// every proxy its own port instead of repeating the last one.
func TestRenderAllIndividualUsesEachOwnPort(t *testing.T) {
	proxies := []*store.Proxy{
		proxy("a", "up_a", "pa", port(21001)),
		proxy("b", "up_b", "pb", port(21002)),
		proxy("c", "up_c", "pc", port(21003)),
	}
	entries, text := RenderAll(proxies, Options{Format: FormatURL, Protocol: ProtocolHTTP, Host: "1.2.3.4"})
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	want := []string{
		"http://up_a:pa@1.2.3.4:21001",
		"http://up_b:pb@1.2.3.4:21002",
		"http://up_c:pc@1.2.3.4:21003",
	}
	for i, e := range entries {
		if e.Text != want[i] {
			t.Fatalf("entry %d: got %q, want %q", i, e.Text, want[i])
		}
	}
	lines := strings.Split(text, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	for i, line := range lines {
		if line != want[i] {
			t.Fatalf("line %d: got %q, want %q", i, line, want[i])
		}
	}
}

// TestRenderAllSharedUsesTheSharedPort proves that the shared mode ignores the
// individual port of a proxy.
func TestRenderAllSharedUsesTheSharedPort(t *testing.T) {
	proxies := []*store.Proxy{
		proxy("a", "up_a", "pa", port(21001)),
		proxy("b", "up_b", "pb", port(21002)),
	}
	entries, _ := RenderAll(proxies, Options{Format: FormatURL, Protocol: ProtocolHTTP, Host: "h", Port: 18792})
	for _, e := range entries {
		if !strings.HasSuffix(e.Text, "@h:18792") {
			t.Fatalf("got %q", e.Text)
		}
	}
}
