package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateSubscriptionURLRejects(t *testing.T) {
	cases := []struct {
		name string
		url  string
	}{
		{"loopback", "http://127.0.0.1/x"},
		{"loopback range", "http://127.9.9.9/x"},
		{"cloud metadata", "http://169.254.169.254/"},
		{"localhost", "http://localhost/x"},
		{"file scheme", "file:///etc/passwd"},
		{"ipv6 loopback", "http://[::1]/x"},
		{"private 10", "http://10.0.0.1/x"},
		{"private 172", "http://172.16.0.1/x"},
		{"private 192", "http://192.168.1.1/x"},
		{"unspecified", "http://0.0.0.0/x"},
		{"ipv6 unique local", "http://[fc00::1]/x"},
		{"ipv6 link local", "http://[fe80::1]/x"},
		{"gcp metadata name", "http://metadata.google.internal/"},
		{"internal suffix", "http://box.internal/x"},
		{"local suffix", "http://printer.local/x"},
		{"no scheme", "//example.com/x"},
		{"empty", ""},
		{"whitespace", "   "},
		{"ftp scheme", "ftp://example.com/x"},
		{"gopher scheme", "gopher://example.com/x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateSubscriptionURL(tc.url); err == nil {
				t.Fatalf("validateSubscriptionURL(%q) = nil, want an error", tc.url)
			}
		})
	}
}

func TestValidateSubscriptionURLAccepts(t *testing.T) {
	cases := []struct {
		name string
		url  string
	}{
		{"public https", "https://example.com/sub"},
		{"public http", "http://sub.example.com/list"},
		{"https with port", "https://example.com:8443/sub"},
		{"https with query", "https://example.com/sub?token=abc&type=clash"},
		{"public ip", "https://93.184.216.34/sub"},
		{"public ipv6", "https://[2606:2800:220:1:248:1893:25c8:1946]/sub"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateSubscriptionURL(tc.url); err != nil {
				t.Fatalf("validateSubscriptionURL(%q) = %v, want nil", tc.url, err)
			}
		})
	}
}

// TestFetchSubscriptionRefusesPrivateAddress proves that the download itself
// is fenced in, not only the address that is checked before the call.
func TestFetchSubscriptionRefusesPrivateAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("proxies: []"))
	}))
	defer server.Close()

	if _, err := fetchSubscription(server.URL); err == nil {
		t.Fatal("fetchSubscription on a loopback address = nil error, want an error")
	}
}

// TestFetchSubscriptionRefusesFileScheme makes sure a scheme that the
// standard client would happily follow is refused before any request.
func TestFetchSubscriptionRefusesFileScheme(t *testing.T) {
	if _, err := fetchSubscription("file:///etc/passwd"); err == nil {
		t.Fatal("fetchSubscription on a file address = nil error, want an error")
	}
}

// TestFetchSubscriptionErrorIsChinese keeps the message readable for the
// administrator who typed the address.
func TestFetchSubscriptionErrorIsChinese(t *testing.T) {
	_, err := fetchSubscription("http://127.0.0.1/x")
	if err == nil {
		t.Fatal("fetchSubscription on a loopback address = nil error, want an error")
	}
	if !strings.Contains(err.Error(), "订阅地址") {
		t.Fatalf("error %q does not mention the subscription address", err)
	}
}
