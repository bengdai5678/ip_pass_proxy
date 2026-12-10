package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"unicornproxy/internal/store"
	"unicornproxy/web"
)

// withUser attaches the signed-in account to the request context.
func withUser(ctx context.Context, user *store.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// userFrom reads the signed-in account from the request context.
func userFrom(ctx context.Context) *store.User {
	user, _ := ctx.Value(userContextKey).(*store.User)
	return user
}

// webRoot locates the directory holding the static frontend. An empty result
// means the embedded copy is used instead.
func webRoot() string {
	if dir := os.Getenv("UP_WEB_DIR"); dir != "" {
		return dir
	}
	exe, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "web")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	if info, err := os.Stat("web"); err == nil && info.IsDir() {
		return "web"
	}
	return ""
}

// encodingOffer is one encoding the server can produce.
//
// The offers are listed from the most compact to the least compact one, and
// that order breaks a tie in the quality values.
type encodingOffer struct {
	name string
}

// negotiateEncoding picks the best content encoding the client accepts.
//
// The result is empty when the plain form should be served, which is the case
// when the client asked for the identity encoding or for encodings that are
// not on offer.
//
// The offers are listed from the most compact to the least compact one, and
// that order also breaks a tie in the quality values. Browsers send the
// encodings in the order "gzip, deflate, br", so without the tie break the
// larger gzip variant would win over the smaller brotli one.
func negotiateEncoding(header string, offers []encodingOffer) string {
	if strings.TrimSpace(header) == "" {
		return ""
	}
	// The quality the client assigned to each encoding it mentioned.
	quality := map[string]float64{}
	wildcard := false
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(part, ";")
		name := strings.ToLower(strings.TrimSpace(fields[0]))
		value := 1.0
		for _, field := range fields[1:] {
			field = strings.TrimSpace(field)
			if !strings.HasPrefix(field, "q=") {
				continue
			}
			parsed, err := strconv.ParseFloat(strings.TrimSpace(field[2:]), 64)
			if err != nil {
				value = 0
				continue
			}
			value = parsed
		}
		if name == "*" {
			if value > 0 {
				wildcard = true
			}
			continue
		}
		quality[name] = value
	}
	best := ""
	bestQuality := 0.0
	for _, offer := range offers {
		value, ok := quality[offer.name]
		if !ok {
			if wildcard {
				value = 1
			} else {
				continue
			}
		}
		if value <= 0 {
			continue
		}
		// The first offer with the highest quality wins, and the offers are
		// ordered from the most compact to the least compact one.
		if value > bestQuality {
			best = offer.name
			bestQuality = value
		}
	}
	return best
}

// serveAsset writes one asset with the encoding the client asked for.
//
// The compressed variants are pre-computed at startup, so the response is
// written from memory without any compression work per request.
func serveAsset(w http.ResponseWriter, r *http.Request, name string, asset *web.Asset) {
	var offers []encodingOffer
	if asset.Brotli != nil {
		offers = append(offers, encodingOffer{name: "br"})
	}
	if asset.Gzip != nil {
		offers = append(offers, encodingOffer{name: "gzip"})
	}
	encoding := negotiateEncoding(r.Header.Get("Accept-Encoding"), offers)
	body := asset.Plain
	switch encoding {
	case "br":
		body = asset.Brotli
	case "gzip":
		body = asset.Gzip
	}
	if encoding != "" {
		w.Header().Set("Content-Encoding", encoding)
	}
	w.Header().Set("Content-Type", contentTypeFor(name))
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// contentTypeFor returns the media type of a frontend asset.
func contentTypeFor(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}

// staticHandler serves the frontend assets and falls back to index.html so that
// the single-page application can handle its own routes.
//
// The assets are served from disk when a web directory is available and from
// the embedded copy otherwise, so the binary works from any location. Both
// copies are served from their pre-compressed variants, which keeps the
// transfer small on slow links.
func (s *Server) staticHandler() http.Handler {
	root := webRoot()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean(r.URL.Path)
		if strings.HasPrefix(clean, "/api/") {
			writeError(w, http.StatusNotFound, "Not found.")
			return
		}
		if strings.HasSuffix(clean, ".html") {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		// The single-page application owns the routes, so any unknown path
		// falls back to index.html.
		if root != "" {
			path := filepath.Join(root, clean)
			if asset, ok := web.DiskAsset(path); ok {
				serveAsset(w, r, asset.Name, asset)
				return
			}
			// The path is not a file, so the index page is served.
			index, ok := web.DiskAsset(filepath.Join(root, "index.html"))
			if !ok {
				writeError(w, http.StatusNotFound, "Not found.")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			serveAsset(w, r, index.Name, index)
			return
		}
		// The embedded copy is served from the pre-compressed variants.
		name := strings.TrimPrefix(clean, "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		asset, ok := web.Assets()[name]
		if !ok {
			// Unknown paths belong to the single-page application, so the
			// index page is served instead.
			asset, ok = web.Assets()["index.html"]
			if !ok {
				writeError(w, http.StatusNotFound, "Not found.")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
		}
		serveAsset(w, r, asset.Name, asset)
	})
}
