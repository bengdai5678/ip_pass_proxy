// Package api serves the workspace HTTP API.
package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"unicornproxy/internal/config"
	"unicornproxy/internal/core"
	"unicornproxy/internal/store"
)

// Server wires the HTTP API to the store and the forwarding core.
type Server struct {
	cfg     *config.Config
	store   *store.Store
	forward *core.Forwarder
	// nodeMu guards the listeners of the server nodes.
	nodeMu sync.Mutex
	// nodes holds the running listener of every server node, by node id.
	nodes map[string]*core.NodeListener
}

// New creates the API server.
func New(cfg *config.Config, st *store.Store, forward *core.Forwarder) *Server {
	return &Server{cfg: cfg, store: st, forward: forward, nodes: map[string]*core.NodeListener{}}
}

// Handler returns the routed HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/setup", s.handleSetup)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/auth/register", s.handleLogin)
	mux.HandleFunc("/api/auth/activate", s.auth(s.handleSelfActivate))
	mux.HandleFunc("/api/auth/logout", s.handleLogout)
	mux.HandleFunc("/api/auth/password", s.auth(s.handleChangePassword))
	mux.HandleFunc("/api/me", s.auth(s.handleMe))
	mux.HandleFunc("/api/dashboard", s.auth(s.handleDashboard))

	mux.HandleFunc("/api/proxies", s.auth(s.handleProxies))
	mux.HandleFunc("/api/proxies/import", s.auth(s.handleImportProxies))
	mux.HandleFunc("/api/proxies/export", s.auth(s.handleExportProxies))
	mux.HandleFunc("/api/proxies/check", s.auth(s.handleCheckProxies))
	mux.HandleFunc("/api/proxies/delete", s.auth(s.handleDeleteProxies))
	mux.HandleFunc("/api/proxies/", s.auth(s.handleProxyByID))

	mux.HandleFunc("/api/admin/status", s.admin(s.handleAdminStatus))
	mux.HandleFunc("/api/admin/relay", s.admin(s.handleAdminRelay))
	mux.HandleFunc("/api/admin/relay/scan", s.admin(s.handleAdminRelayScan))
	mux.HandleFunc("/api/admin/core", s.admin(s.handleAdminCore))
	mux.HandleFunc("/api/admin/core/start", s.admin(s.handleAdminCoreStart))
	mux.HandleFunc("/api/admin/core/stop", s.admin(s.handleAdminCoreStop))
	mux.HandleFunc("/api/admin/bridges", s.admin(s.handleAdminBridges))
	mux.HandleFunc("/api/admin/bridges/", s.admin(s.handleAdminBridgesByID))
	mux.HandleFunc("/api/admin/bridges/check", s.admin(s.handleAdminBridgesCheck))
	mux.HandleFunc("/api/admin/bridges/delete", s.admin(s.handleAdminBridgesDelete))
	mux.HandleFunc("/api/admin/bridges/import", s.admin(s.handleAdminBridgesImport))
	mux.HandleFunc("/api/admin/server-nodes", s.admin(s.handleAdminServerNodes))
	mux.HandleFunc("/api/admin/server-nodes/", s.admin(s.handleAdminServerNodesByID))
	mux.HandleFunc("/api/admin/subscriptions", s.admin(s.handleAdminSubscriptions))
	mux.HandleFunc("/api/admin/subscriptions/", s.admin(s.handleAdminSubscriptionsByID))
	mux.HandleFunc("/api/admin/subscriptions/search", s.admin(s.handleAdminSubscriptionSearch))
	mux.HandleFunc("/api/admin/invitations", s.admin(s.handleAdminInvitations))
	mux.HandleFunc("/api/admin/invitations/", s.admin(s.handleAdminInvitationsByID))
	mux.HandleFunc("/api/admin/users", s.admin(s.handleAdminUsers))
	mux.HandleFunc("/api/admin/users/", s.admin(s.handleAdminUsersByID))
	mux.HandleFunc("/api/admin/settings", s.admin(s.handleAdminSettings))

	// The Clash subscription of a server node is public: the link itself is
	// the credential.
	mux.HandleFunc("/sub/", s.handleServerSubscription)

	mux.Handle("/", s.staticHandler())
	return s.withMiddleware(mux)
}

// ---------------------------------------------------------------- middleware

// withMiddleware applies the security headers shared by every response.
func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// contextKey is the type used for request-scoped values.
type contextKey string

const userContextKey contextKey = "user"

// auth requires a signed-in account.
func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.currentUser(r)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if user == nil {
			writeError(w, http.StatusUnauthorized, "Please sign in to continue.")
			return
		}
		if !user.Enabled {
			writeError(w, http.StatusForbidden, "账户已被停用。")
			return
		}
		if !s.accessGranted(user) {
			writeError(w, http.StatusForbidden, "账户使用期限已到期，请补充使用时长。")
			return
		}
		next(w, r.WithContext(withUser(r.Context(), user)))
	}
}

// admin requires a signed-in administrator.
func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request) {
		user := userFrom(r.Context())
		if user.Role != "admin" {
			writeError(w, http.StatusForbidden, "Administrator access is required.")
			return
		}
		next(w, r)
	})
}

// accessGranted reports whether the account still has usable access time.
func (s *Server) accessGranted(user *store.User) bool {
	if user.Role == "admin" {
		return true
	}
	if !user.AccessEnabled {
		return false
	}
	if user.AccessPermanent {
		return true
	}
	if user.AccessExpiresAt == nil {
		return true
	}
	return time.Now().Before(*user.AccessExpiresAt)
}

// currentUser resolves the session cookie to an account.
func (s *Server) currentUser(r *http.Request) (*store.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, nil
	}
	return s.store.GetSessionUser(cookie.Value)
}

// ---------------------------------------------------------------- helpers

// writeJSON sends a JSON payload.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("encode response: %v", err)
	}
}

// writeError sends a JSON error message.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeBody decodes at most 8 MiB from a JSON request body.
func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 8<<20))
	return decoder.Decode(target)
}

// intQuery reads an integer query parameter.
func intQuery(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

// boolQuery reads a boolean query parameter.
func boolQuery(r *http.Request, key string, fallback bool) bool {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

// idList splits a comma-separated identifier list.
func idList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
