package parser

import "testing"

func TestParseFormats(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		wantType string
		wantHost string
		wantPort int
		wantUser string
		wantPass string
	}{
		{"address first", "proxy.example.com:1080:user1:pass1", "http", "proxy.example.com", 1080, "user1", "pass1"},
		{"account first", "user2:pass2@proxy2.example.com:8080", "http", "proxy2.example.com", 8080, "user2", "pass2"},
		{"grouped", "proxy3.example.com:3128@user3:pass3", "http", "proxy3.example.com", 3128, "user3", "pass3"},
		{"socks5 scheme", "socks5://user4:pass4@proxy4.example.com:9050", "socks5", "proxy4.example.com", 9050, "user4", "pass4"},
		{"http scheme", "http://user5:pass5@proxy5.example.com:8000", "http", "proxy5.example.com", 8000, "user5", "pass5"},
		{"https scheme", "https://user6:pass6@proxy6.example.com:8443", "https", "proxy6.example.com", 8443, "user6", "pass6"},
		{"password with colon", "user:pa:ss@proxy.example.com:1080", "http", "proxy.example.com", 1080, "user", "pa:ss"},
		{"no credential", "proxy.example.com:1080", "http", "proxy.example.com", 1080, "", ""},
		{"scheme without credential", "http://proxy7.example.com:8080", "http", "proxy7.example.com", 8080, "", ""},
		{"socks5 scheme without credential", "socks5://proxy8.example.com:1080", "socks5", "proxy8.example.com", 1080, "", ""},
		{"scheme with trailing credentials", "socks5h://proxy9.example.com:1080:user9:pass9", "socks5h", "proxy9.example.com", 1080, "user9", "pass9"},
		{"scheme with grouped credentials", "https://proxy10.example.com:443@user10:pass10", "https", "proxy10.example.com", 443, "user10", "pass10"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entries, err := Parse(tc.line)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.line, err)
			}
			if len(entries) != 1 {
				t.Fatalf("expected 1 entry, got %d", len(entries))
			}
			got := entries[0]
			if got.Type != tc.wantType || got.Server != tc.wantHost || got.Port != tc.wantPort ||
				got.Username != tc.wantUser || got.Password != tc.wantPass {
				t.Fatalf("got %+v, want type=%s host=%s port=%d user=%s pass=%s",
					got, tc.wantType, tc.wantHost, tc.wantPort, tc.wantUser, tc.wantPass)
			}
		})
	}
}

func TestParseMixedBatch(t *testing.T) {
	text := `proxy1.example.com:1080:username:password
username:password@proxy2.example.com:1080
proxy3.example.com:1080@username:password
socks5://username:password@proxy4.example.com:1080
# a comment line

proxy5.example.com:1081:user2:pass2`
	entries, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(entries) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(entries))
	}
}

func TestParseDeduplicates(t *testing.T) {
	text := "proxy.example.com:1080:user:pass\nproxy.example.com:1080:user:pass"
	entries, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry after dedupe, got %d", len(entries))
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, err := Parse("this is not a proxy line at all"); err == nil {
		t.Fatal("expected an error for an unparsable line")
	}
}

func TestParseRejectsBadPort(t *testing.T) {
	if _, err := Parse("proxy.example.com:notaport:user:pass"); err == nil {
		t.Fatal("expected an error for an invalid port")
	}
}

// TestParseCredentialSideDetection covers the "address:port@username:password"
// shape, whose password may be purely numeric and therefore indistinguishable
// from a port. The side that holds the address has to be recognised from the
// shape of its host part.
func TestParseCredentialSideDetection(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		wantType string
		wantHost string
		wantPort int
		wantUser string
		wantPass string
	}{
		{"numeric password after address", "1.2.3.4:8080@user:12345", "http", "1.2.3.4", 8080, "user", "12345"},
		{"alphanumeric password after address", "1.2.3.4:8080@user:pass", "http", "1.2.3.4", 8080, "user", "pass"},
		{"account first", "user:pass@1.2.3.4:8080", "http", "1.2.3.4", 8080, "user", "pass"},
		{"numeric password before address", "user:12345@1.2.3.4:8080", "http", "1.2.3.4", 8080, "user", "12345"},
		{"hostname after address", "proxy.example.com:1080@username:password", "http", "proxy.example.com", 1080, "username", "password"},
		{"hostname before address", "username:password@proxy.example.com:1080", "http", "proxy.example.com", 1080, "username", "password"},
		{"numeric password after hostname", "proxy.example.com:1080@username:12345", "http", "proxy.example.com", 1080, "username", "12345"},
		{"numeric password before hostname", "username:12345@proxy.example.com:1080", "http", "proxy.example.com", 1080, "username", "12345"},
		{"lowest port as password", "1.2.3.4:8080@user:1", "http", "1.2.3.4", 8080, "user", "1"},
		{"highest port as password", "1.2.3.4:8080@user:65535", "http", "1.2.3.4", 8080, "user", "65535"},
		{"numeric password with scheme", "socks5://1.2.3.4:8080@user:12345", "socks5", "1.2.3.4", 8080, "user", "12345"},
		{"ip wins over dotted name", "1.2.3.4:8080@user.name:12345", "http", "1.2.3.4", 8080, "user.name", "12345"},
		{"dotted name wins over bare word", "proxy.example.com:1080@user:12345", "http", "proxy.example.com", 1080, "user", "12345"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entries, err := Parse(tc.line)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.line, err)
			}
			if len(entries) != 1 {
				t.Fatalf("expected 1 entry, got %d", len(entries))
			}
			got := entries[0]
			if got.Type != tc.wantType || got.Server != tc.wantHost || got.Port != tc.wantPort ||
				got.Username != tc.wantUser || got.Password != tc.wantPass {
				t.Fatalf("got %+v, want type=%s host=%s port=%d user=%s pass=%s",
					got, tc.wantType, tc.wantHost, tc.wantPort, tc.wantUser, tc.wantPass)
			}
		})
	}
}

// TestParseUnaffectedFormats makes sure the formats without "@" are untouched
// by the credential side detection. The literal word "port" is not a valid
// port number, so those lines have always been rejected - the point here is
// that the side detection does not change that.
func TestParseUnaffectedFormats(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		wantType string
		wantHost string
		wantPort int
		wantUser string
		wantPass string
	}{
		{"no credential", "1.2.3.4:8080", "http", "1.2.3.4", 8080, "", ""},
		{"four fields with numeric port", "1.2.3.4:8080:user:12345", "http", "1.2.3.4", 8080, "user", "12345"},
		{"scheme with credential", "socks5://user:pass@proxy.example.com:1080", "socks5", "proxy.example.com", 1080, "user", "pass"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entries, err := Parse(tc.line)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.line, err)
			}
			if len(entries) != 1 {
				t.Fatalf("expected 1 entry, got %d", len(entries))
			}
			got := entries[0]
			if got.Type != tc.wantType || got.Server != tc.wantHost || got.Port != tc.wantPort ||
				got.Username != tc.wantUser || got.Password != tc.wantPass {
				t.Fatalf("got %+v, want type=%s host=%s port=%d user=%s pass=%s",
					got, tc.wantType, tc.wantHost, tc.wantPort, tc.wantUser, tc.wantPass)
			}
		})
	}
}

// TestParseRejectsNonNumericPort documents the pre-existing behaviour for
// lines whose port is not a number, both with and without "@".
func TestParseRejectsNonNumericPort(t *testing.T) {
	for _, line := range []string{"host:port:user:pass", "socks5://user:pass@host:port"} {
		if _, err := Parse(line); err == nil {
			t.Fatalf("expected an error for %q", line)
		}
	}
}
