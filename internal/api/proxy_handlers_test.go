package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"unicornproxy/internal/config"
	"unicornproxy/internal/core"
	"unicornproxy/internal/store"
)

// testResolver is a forwarder resolver that knows a single proxy.
type testResolver struct {
	st    *store.Store
	proxy *store.Proxy
}

func (r *testResolver) Resolve(username, password string) (*store.Proxy, error) {
	return r.proxy, nil
}

func (r *testResolver) Touch(proxyID string, bytes int64) {
	r.st.AddProxyTraffic(proxyID, bytes)
}

// newTestAPI wires an API server on a temporary database.
func newTestAPI(t *testing.T) (*Server, *store.Store, *store.Proxy) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	user := &store.User{
		ID: "user-1", Name: "owner", Email: "owner@example.com",
		PasswordHash: "x", Role: "user", Enabled: true,
		CreatedAt: time.Now(), AccessEnabled: true, AccessState: "active",
		AccessPermanent: true,
	}
	if err := st.CreateUser(user); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := st.CreateSession("session-1", user.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	proxy := &store.Proxy{
		ID: "proxy-1", UserID: user.ID, Name: "origin", Type: "http",
		// The upstream does not exist, so the probe fails fast and the check
		// finishes long before the timeout of the test.
		Server: "127.0.0.1", Port: 1, Enabled: true,
		EndpointUsername: "ep", EndpointPassword: "ep",
		Status: "pending", CreatedAt: time.Now(), EndpointMode: "shared",
	}
	if err := st.CreateProxy(proxy); err != nil {
		t.Fatalf("CreateProxy: %v", err)
	}

	cfg := &config.Config{
		PortRangeStart: 21000, PortRangeEnd: 21010, PerUserLimit: 5,
		CheckTimeout: 2 * time.Second,
	}
	resolver := &testResolver{st: st, proxy: proxy}
	forward := core.New(resolver, 2*time.Second)
	return New(cfg, st, forward), st, proxy
}

// authenticated builds a request that carries the session cookie.
func authenticated(method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "session-1"})
	return r
}

// TestCheckDoesNotResurrectAStoppedProxy proves that a health check that runs
// while the user stops the proxy does not bring it back.
//
// The check probes the upstream and then writes its result. If it wrote the
// whole record back, the snapshot it took before the probe — in which the
// proxy was still enabled — would restore the proxy that the user has just
// stopped.
func TestCheckDoesNotResurrectAStoppedProxy(t *testing.T) {
	srv, st, proxy := newTestAPI(t)

	// The check reads the record first, exactly as the handler does.
	stale, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}

	// The user stops the proxy while the probe is running.
	if err := st.UpdateProxyEnabled(proxy.ID, false); err != nil {
		t.Fatalf("UpdateProxyEnabled: %v", err)
	}

	// The probe finishes and writes its result.
	srv.checkProxy(context.Background(), stale, 2*time.Second)

	got, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Enabled {
		t.Fatal("the check brought the stopped proxy back")
	}
	if got.Status == "pending" {
		t.Fatal("the check did not write its result")
	}
}

// TestCheckDoesNotDropAFreshlyAllocatedPort proves that a health check does
// not remove a port that was allocated while the probe was running.
//
// The port stays in the pool, so a proxy whose row no longer points at it
// would leave the pool with an orphan.
func TestCheckDoesNotDropAFreshlyAllocatedPort(t *testing.T) {
	srv, st, proxy := newTestAPI(t)

	stale, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}

	// A port is allocated while the probe is running.
	port := 21001
	now := time.Now()
	if err := st.UpdateProxyPort(proxy.ID, &port, "leased", &now, &now, nil, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}
	if _, err := st.ClaimPort(proxy.ID, proxy.UserID, 21000, 21010); err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}

	srv.checkProxy(context.Background(), stale, 2*time.Second)

	got, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.LocalPort == nil || *got.LocalPort != port {
		t.Fatalf("the check dropped the allocated port: %+v", got.LocalPort)
	}
	if got.EndpointMode != "leased" {
		t.Fatalf("the check changed the mode of the port: %+v", got.EndpointMode)
	}
}

// TestPatchDoesNotOverwriteConcurrentChanges proves that an edit that
// arrives while a check is running keeps the columns that the edit does not
// touch.
func TestPatchDoesNotOverwriteConcurrentChanges(t *testing.T) {
	srv, st, proxy := newTestAPI(t)

	// The user stops the proxy and a check reports a result at the same time.
	if err := st.UpdateProxyEnabled(proxy.ID, false); err != nil {
		t.Fatalf("UpdateProxyEnabled: %v", err)
	}
	now := time.Now()
	if err := st.UpdateProxyCheck(proxy.ID, "ready", "", 12, "203.0.113.5", &now, ""); err != nil {
		t.Fatalf("UpdateProxyCheck: %v", err)
	}

	// The user renames the proxy.
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, authenticated(http.MethodPatch, "/api/proxies/proxy-1",
		`{"name":"renamed"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH answered %d: %s", rec.Code, rec.Body.String())
	}

	got, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Name != "renamed" {
		t.Fatalf("the rename was lost: %+v", got.Name)
	}
	if got.Enabled {
		t.Fatal("the edit brought the stopped proxy back")
	}
	if got.Status != "ready" || got.ExitIP != "203.0.113.5" {
		t.Fatalf("the edit dropped the result of the check: %+v", got)
	}
}

// TestPatchStopKeepsTheAllocatedPort proves that stopping a proxy leaves its
// port alone.
func TestPatchStopKeepsTheAllocatedPort(t *testing.T) {
	srv, st, proxy := newTestAPI(t)

	port := 21002
	now := time.Now()
	if err := st.UpdateProxyPort(proxy.ID, &port, "leased", &now, &now, nil, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, authenticated(http.MethodPatch, "/api/proxies/proxy-1",
		`{"enabled":false}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH answered %d: %s", rec.Code, rec.Body.String())
	}

	got, err := st.GetProxy(proxy.ID)
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Enabled {
		t.Fatal("the proxy was not stopped")
	}
	if got.LocalPort == nil || *got.LocalPort != port {
		t.Fatalf("the stop dropped the port: %+v", got.LocalPort)
	}
}
