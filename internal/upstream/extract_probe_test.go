package upstream

import "testing"

func TestExtractIPShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"json with headers", "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n{\"ip\":\"1.2.3.4\"}", "1.2.3.4"},
		{"json bare", `{"ip":"1.2.3.4"}`, "1.2.3.4"},
		{"json ipv6", `{"ip":"2001:db8::1"}`, "2001:db8::1"},
		{"json with spaces", `{"ip": "1.2.3.4"}`, "1.2.3.4"},
		{"plain", "1.2.3.4", "1.2.3.4"},
		{"plain with headers", "HTTP/1.1 200 OK\r\n\r\n1.2.3.4", "1.2.3.4"},
		{"plain text", "Your IP is 1.2.3.4\n", "1.2.3.4"},
		{"empty", "", ""},
		{"not an ip", "no address here", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractIP(tc.body)
			if got != tc.want {
				t.Errorf("extractIP(%q) = %q, want %q", tc.body, got, tc.want)
			}
		})
	}
}
