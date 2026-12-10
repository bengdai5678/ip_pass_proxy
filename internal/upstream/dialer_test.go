package upstream

import "testing"

func TestParseCheckURL(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantOK  bool
		address string
		host    string
		path    string
	}{
		{name: "empty", raw: ""},
		{name: "blank", raw: "   "},
		{name: "no scheme", raw: "api.ipify.org", wantOK: false},
		{name: "unsupported scheme", raw: "ftp://api.ipify.org", wantOK: false},
		{name: "not a url", raw: "://", wantOK: false},
		{
			name:    "http default port",
			raw:     "http://api.ipify.org?format=json",
			wantOK:  true,
			address: "api.ipify.org:80",
			host:    "api.ipify.org",
			path:    "/?format=json",
		},
		{
			name:    "https default port",
			raw:     "https://api.ipify.org",
			wantOK:  true,
			address: "api.ipify.org:443",
			host:    "api.ipify.org",
			path:    "/",
		},
		{
			name:    "explicit port",
			raw:     "http://echo.example.com:8080/check",
			wantOK:  true,
			address: "echo.example.com:8080",
			host:    "echo.example.com:8080",
			path:    "/check",
		},
		{
			name:    "ipv6 literal",
			raw:     "http://[2001:db8::1]:9000/ip",
			wantOK:  true,
			address: "[2001:db8::1]:9000",
			host:    "[2001:db8::1]:9000",
			path:    "/ip",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target, ok := ParseCheckURL(tc.raw)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if target.Address != tc.address {
				t.Errorf("address = %q, want %q", target.Address, tc.address)
			}
			if target.Host != tc.host {
				t.Errorf("host = %q, want %q", target.Host, tc.host)
			}
			if target.Path != tc.path {
				t.Errorf("path = %q, want %q", target.Path, tc.path)
			}
		})
	}
}

func TestDefaultCheckTargets(t *testing.T) {
	targets := defaultCheckTargets()
	if len(targets) == 0 {
		t.Fatal("the built-in echo services must not be empty")
	}
	for _, target := range targets {
		if target.Address == "" || target.Host == "" || target.Path == "" {
			t.Fatalf("incomplete target: %+v", target)
		}
	}
}
