package api

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/andybalholm/brotli"
	"unicornproxy/web"
)

func TestNegotiateEncoding(t *testing.T) {
	br := encodingOffer{name: "br"}
	gzipOffer := encodingOffer{name: "gzip"}
	// The offers are ordered from the most compact to the least compact one,
	// which is how a tie in the quality values is broken.
	both := []encodingOffer{br, gzipOffer}

	cases := []struct {
		name   string
		header string
		offers []encodingOffer
		want   string
	}{
		{"no header", "", both, ""},
		{"identity only", "identity", both, ""},
		{"gzip", "gzip", both, "gzip"},
		{"br", "br", both, "br"},
		// The browser order "gzip, deflate, br" must still yield brotli,
		// because it is the more compact one.
		{"browser order", "gzip, deflate, br", both, "br"},
		{"gzip and br", "gzip, br", both, "br"},
		{"br and gzip", "br, gzip", both, "br"},
		{"br preferred by q", "gzip;q=0.5, br;q=0.9", both, "br"},
		{"gzip preferred by q", "br;q=0.1, gzip;q=0.8", both, "gzip"},
		{"zero quality rejected", "gzip;q=0", both, ""},
		{"br zeroed gzip wins", "br;q=0, gzip", both, "gzip"},
		{"unknown encoding", "deflate", both, ""},
		{"wildcard", "*", both, "br"},
		{"case insensitive", "GZIP", both, "gzip"},
		{"only gzip offered", "br", []encodingOffer{gzipOffer}, ""},
		{"only gzip offered gzip asked", "gzip", []encodingOffer{gzipOffer}, "gzip"},
		{"broken quality", "gzip;q=abc", both, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := negotiateEncoding(tc.header, tc.offers)
			if got != tc.want {
				t.Errorf("negotiateEncoding(%q) = %q, want %q", tc.header, got, tc.want)
			}
		})
	}
}

// decodeEncodedBody decodes an encoded body according to its content encoding.
func decodeEncodedBody(t *testing.T, encoding string, body []byte) []byte {
	t.Helper()
	switch encoding {
	case "":
		return body
	case "gzip":
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		out, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("gzip read: %v", err)
		}
		return out
	case "br":
		out, err := io.ReadAll(brotli.NewReader(bytes.NewReader(body)))
		if err != nil {
			t.Fatalf("brotli read: %v", err)
		}
		return out
	default:
		t.Fatalf("unexpected encoding %q", encoding)
		return nil
	}
}

// TestEmbeddedAssetsServeCompressed checks that the embedded frontend is
// served with the encoding the client asked for, and that the decoded body
// is the original asset.
func TestEmbeddedAssetsServeCompressed(t *testing.T) {
	server := &Server{}
	handler := server.staticHandler()
	// The disk copy must not be used by this test.
	t.Setenv("UP_WEB_DIR", "")
	assets := web.Assets()
	if len(assets) == 0 {
		t.Fatal("no embedded assets")
	}

	for name, asset := range assets {
		for _, encoding := range []string{"", "gzip", "br"} {
			header := ""
			if encoding != "" {
				header = encoding
			}
			req := httptest.NewRequest(http.MethodGet, "/"+name, nil)
			if header != "" {
				req.Header.Set("Accept-Encoding", header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("%s with %q: status %d", name, header, rec.Code)
			}
			got := rec.Header().Get("Content-Encoding")
			want := encoding
			if encoding != "" && asset.Brotli == nil && encoding == "br" {
				want = ""
			}
			if encoding == "gzip" && asset.Gzip == nil {
				want = ""
			}
			if got != want {
				t.Fatalf("%s with %q: content-encoding %q, want %q", name, header, got, want)
			}
			if got != "" && rec.Header().Get("Vary") != "Accept-Encoding" {
				t.Errorf("%s with %q: missing Vary header", name, header)
			}
			body := decodeEncodedBody(t, got, rec.Body.Bytes())
			if !bytes.Equal(body, asset.Plain) {
				t.Errorf("%s with %q: decoded body differs from the original", name, header)
			}
			if got != "" && len(rec.Body.Bytes()) >= len(asset.Plain) {
				t.Errorf("%s with %q: compressed body is not smaller", name, header)
			}
		}
	}
}

// TestEmbeddedIndexFallsBack checks that an unknown route serves the single
// page application entry point.
func TestEmbeddedIndexFallsBack(t *testing.T) {
	server := &Server{}
	handler := server.staticHandler()
	t.Setenv("UP_WEB_DIR", "")

	req := httptest.NewRequest(http.MethodGet, "/proxies/42", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	index := web.Assets()["index.html"]
	if index == nil {
		t.Fatal("no embedded index.html")
	}
	if !bytes.Equal(rec.Body.Bytes(), index.Plain) {
		t.Error("unknown route did not serve index.html")
	}
}

// TestDiskAssetsServeCompressed checks that the on-disk frontend is served
// with the encoding the client asked for, the same way the embedded copy is.
func TestDiskAssetsServeCompressed(t *testing.T) {
	dir := t.TempDir()
	body := bytes.Repeat([]byte("console.log('hello world');"), 2000)
	if err := os.WriteFile(filepath.Join(dir, "app.js"), body, 0o644); err != nil {
		t.Fatalf("write app.js: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	t.Setenv("UP_WEB_DIR", dir)

	server := &Server{}
	handler := server.staticHandler()

	for _, encoding := range []string{"", "gzip", "br"} {
		req := httptest.NewRequest(http.MethodGet, "/app.js", nil)
		if encoding != "" {
			req.Header.Set("Accept-Encoding", encoding)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("app.js with %q: status %d", encoding, rec.Code)
		}
		got := rec.Header().Get("Content-Encoding")
		if got != encoding {
			t.Fatalf("app.js with %q: content-encoding %q", encoding, got)
		}
		decoded := decodeEncodedBody(t, got, rec.Body.Bytes())
		if !bytes.Equal(decoded, body) {
			t.Errorf("app.js with %q: decoded body differs", encoding)
		}
		if got != "" && len(rec.Body.Bytes()) >= len(body) {
			t.Errorf("app.js with %q: compressed body is not smaller", encoding)
		}
	}

	// An unknown route serves the index page.
	req := httptest.NewRequest(http.MethodGet, "/proxies/42", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unknown route: status %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("<html>")) {
		t.Error("unknown route did not serve index.html")
	}
}

// TestAssetsAreCompressed checks that the large assets really do have
// compressed variants, and that they are smaller than the original.
func TestAssetsAreCompressed(t *testing.T) {
	assets := web.Assets()
	app, ok := assets["app.js"]
	if !ok {
		t.Fatal("no embedded app.js")
	}
	if app.Gzip == nil || app.Brotli == nil {
		t.Fatal("app.js has no compressed variants")
	}
	if len(app.Brotli) >= len(app.Plain) {
		t.Errorf("brotli variant is %d bytes, plain is %d", len(app.Brotli), len(app.Plain))
	}
	if len(app.Gzip) >= len(app.Plain) {
		t.Errorf("gzip variant is %d bytes, plain is %d", len(app.Gzip), len(app.Plain))
	}
}
