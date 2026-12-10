package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"unicornproxy/internal/config"
	"unicornproxy/internal/core"
	"unicornproxy/internal/store"
)

// newTestServer builds a server on a temporary database.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	cfg := &config.Config{SharedPort: 18792, PortRangeStart: 20000, PortRangeEnd: 20999}
	forward := core.New(&stubResolver{}, 5*1000*1000*1000)
	return New(cfg, st, forward)
}

// stubResolver resolves every credential to nothing.
type stubResolver struct{}

func (s *stubResolver) Resolve(username, password string) (*store.Proxy, error) {
	return nil, nil
}

func (s *stubResolver) Touch(proxyID string, bytes int64) {}

// adminRequest calls an admin endpoint without the session check.
func adminRequest(t *testing.T, s *Server, method, path string) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	switch {
	case path == "/api/admin/core":
		s.handleAdminCore(rec, req)
	case path == "/api/admin/bridges":
		s.handleAdminBridges(rec, req)
	case path == "/api/admin/subscriptions":
		s.handleAdminSubscriptions(rec, req)
	default:
		t.Fatalf("unknown path %s", path)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v body=%s", path, err, rec.Body.String())
	}
	return out
}

// TestAdminCoreCarriesCardFields checks that the shared core card gets every
// field the workspace renders.
func TestAdminCoreCarriesCardFields(t *testing.T) {
	s := newTestServer(t)
	body := adminRequest(t, s, http.MethodGet, "/api/admin/core")
	coreObj, ok := body["core"].(map[string]any)
	if !ok {
		t.Fatalf("core missing: %v", body)
	}
	for _, key := range []string{
		"running", "sharedPort", "activeConnections", "totalConnections",
		"individualPorts", "pid", "version", "nodeCount", "lastError",
		"pendingChanges", "protocol",
	} {
		if _, ok := coreObj[key]; !ok {
			t.Errorf("core.%s missing", key)
		}
	}
	if pid, ok := coreObj["pid"].(float64); !ok || int(pid) != os.Getpid() {
		t.Errorf("core.pid = %v, want %d", coreObj["pid"], os.Getpid())
	}
	if version, ok := coreObj["version"].(string); !ok || version == "" {
		t.Errorf("core.version = %v, want a non-empty string", coreObj["version"])
	}
	if proto, ok := coreObj["protocol"].(string); !ok || proto != "HTTP / HTTPS / SOCKS5" {
		t.Errorf("core.protocol = %v", coreObj["protocol"])
	}
	if pending, ok := coreObj["pendingChanges"].(bool); !ok || pending {
		t.Errorf("core.pendingChanges = %v, want false", coreObj["pendingChanges"])
	}
	// lastError has to be a string, never null: the card renders it directly.
	if _, ok := coreObj["lastError"].(string); !ok {
		t.Errorf("core.lastError = %#v, want a string", coreObj["lastError"])
	}
	if count, ok := coreObj["nodeCount"].(float64); !ok || count != 0 {
		t.Errorf("core.nodeCount = %v, want 0", coreObj["nodeCount"])
	}
}

// TestAdminBridgesCarrySubscriptionSources checks that every node names the
// subscription it came from.
func TestAdminBridgesCarrySubscriptionSources(t *testing.T) {
	s := newTestServer(t)
	admin := &store.User{ID: store.NewID(), Name: "admin", Email: "a@example.com", Role: "admin", Enabled: true}
	if err := s.store.CreateUser(admin); err != nil {
		t.Fatalf("create user: %v", err)
	}
	sub := &store.Subscription{
		ID: store.NewID(), UserID: admin.ID, Name: "机场订阅",
		URL: "https://example.com/sub?token=secret", Enabled: true,
	}
	if err := s.store.CreateSubscription(sub); err != nil {
		t.Fatalf("create subscription: %v", err)
	}
	fromSub := &store.Bridge{
		ID: store.NewID(), UserID: admin.ID, SourceID: sub.ID, Name: "带来源",
		Type: "socks5", Server: "1.2.3.4", Port: 443, Enabled: true, Health: "unknown",
	}
	manual := &store.Bridge{
		ID: store.NewID(), UserID: admin.ID, Name: "手动",
		Type: "socks5", Server: "5.6.7.8", Port: 443, Enabled: true, Health: "unknown",
	}
	for _, b := range []*store.Bridge{fromSub, manual} {
		if err := s.store.CreateBridge(b); err != nil {
			t.Fatalf("create bridge: %v", err)
		}
	}

	body := adminRequest(t, s, http.MethodGet, "/api/admin/bridges")
	items, ok := body["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items = %#v", body["items"])
	}
	byID := map[string]map[string]any{}
	for _, item := range items {
		m := item.(map[string]any)
		byID[m["id"].(string)] = m
	}

	got := byID[fromSub.ID]
	sources, ok := got["subscriptions"].([]any)
	if !ok || len(sources) != 1 {
		t.Fatalf("subscriptions = %#v, want one entry", got["subscriptions"])
	}
	source := sources[0].(map[string]any)
	if source["id"] != sub.ID {
		t.Errorf("subscription id = %v, want %v", source["id"], sub.ID)
	}
	if source["name"] != "机场订阅" {
		t.Errorf("subscription name = %v", source["name"])
	}
	// The address of the source is masked, so that the key never shows.
	display, _ := source["urlDisplay"].(string)
	if display == "" || display == sub.URL {
		t.Errorf("urlDisplay = %q, want a masked address", display)
	}
	ids, ok := got["subscriptionIds"].([]any)
	if !ok || len(ids) != 1 || ids[0].(string) != sub.ID {
		t.Errorf("subscriptionIds = %#v", got["subscriptionIds"])
	}

	// A node that was added by hand gets empty arrays, never null.
	got = byID[manual.ID]
	sources, ok = got["subscriptions"].([]any)
	if !ok || len(sources) != 0 {
		t.Errorf("manual subscriptions = %#v, want an empty array", got["subscriptions"])
	}
	ids, ok = got["subscriptionIds"].([]any)
	if !ok || len(ids) != 0 {
		t.Errorf("manual subscriptionIds = %#v, want an empty array", got["subscriptionIds"])
	}
}

// TestAdminSubscriptionsCarryNodes checks that every subscription names the
// nodes it brought in.
func TestAdminSubscriptionsCarryNodes(t *testing.T) {
	s := newTestServer(t)
	admin := &store.User{ID: store.NewID(), Name: "admin", Email: "a@example.com", Role: "admin", Enabled: true}
	if err := s.store.CreateUser(admin); err != nil {
		t.Fatalf("create user: %v", err)
	}
	sub := &store.Subscription{
		ID: store.NewID(), UserID: admin.ID, Name: "机场订阅",
		URL: "https://example.com/sub", Enabled: true,
	}
	empty := &store.Subscription{
		ID: store.NewID(), UserID: admin.ID, Name: "空订阅", Enabled: true,
	}
	for _, x := range []*store.Subscription{sub, empty} {
		if err := s.store.CreateSubscription(x); err != nil {
			t.Fatalf("create subscription: %v", err)
		}
	}
	node := &store.Bridge{
		ID: store.NewID(), UserID: admin.ID, SourceID: sub.ID, Name: "香港 01",
		Type: "socks5", Server: "1.2.3.4", Port: 443, Enabled: true, Health: "unknown",
	}
	if err := s.store.CreateBridge(node); err != nil {
		t.Fatalf("create bridge: %v", err)
	}

	body := adminRequest(t, s, http.MethodGet, "/api/admin/subscriptions")
	items, ok := body["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items = %#v", body["items"])
	}
	byID := map[string]map[string]any{}
	for _, item := range items {
		m := item.(map[string]any)
		byID[m["id"].(string)] = m
	}

	got := byID[sub.ID]
	nodes, ok := got["nodes"].([]any)
	if !ok || len(nodes) != 1 {
		t.Fatalf("nodes = %#v, want one entry", got["nodes"])
	}
	n := nodes[0].(map[string]any)
	if n["id"] != node.ID || n["name"] != "香港 01" || n["server"] != "1.2.3.4" || n["port"].(float64) != 443 {
		t.Errorf("node = %#v", n)
	}
	ids, ok := got["nodeIds"].([]any)
	if !ok || len(ids) != 1 || ids[0].(string) != node.ID {
		t.Errorf("nodeIds = %#v", got["nodeIds"])
	}
	if count, ok := got["nodeCount"].(float64); !ok || count != 1 {
		t.Errorf("nodeCount = %v, want 1", got["nodeCount"])
	}

	// A subscription without nodes gets empty arrays, never null.
	got = byID[empty.ID]
	nodes, ok = got["nodes"].([]any)
	if !ok || len(nodes) != 0 {
		t.Errorf("empty nodes = %#v, want an empty array", got["nodes"])
	}
	ids, ok = got["nodeIds"].([]any)
	if !ok || len(ids) != 0 {
		t.Errorf("empty nodeIds = %#v, want an empty array", got["nodeIds"])
	}
}

// TestAdminCannotDisableLastAdministrator checks that the workspace refuses to
// disable, demote or delete its only usable administrator. Doing so used to
// lock every operator out of the panel with no way back in.
func TestAdminCannotDisableLastAdministrator(t *testing.T) {
	s := newTestServer(t)
	admin := &store.User{ID: store.NewID(), Name: "admin", Email: "a@example.com", Role: "admin", Enabled: true}
	if err := s.store.CreateUser(admin); err != nil {
		t.Fatalf("create user: %v", err)
	}

	// Disabling the sole administrator is refused.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+admin.ID,
		strings.NewReader(`{"enabled":false}`))
	s.handleAdminUsersByID(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("disable last admin: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	// Demoting the sole administrator is refused too.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+admin.ID,
		strings.NewReader(`{"role":"user"}`))
	s.handleAdminUsersByID(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("demote last admin: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	// Deleting the sole administrator is refused.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/users/"+admin.ID, nil)
	s.handleAdminUsersByID(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("delete last admin: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	// The account is untouched and still usable.
	stored, err := s.store.GetUserByID(admin.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if !stored.Enabled || stored.Role != "admin" {
		t.Errorf("account changed: enabled=%v role=%q, want enabled admin", stored.Enabled, stored.Role)
	}
}

// TestAdminCanDisableSecondAdministrator checks that the guard only blocks the
// last one: with a second administrator present the first may be disabled.
func TestAdminCanDisableSecondAdministrator(t *testing.T) {
	s := newTestServer(t)
	first := &store.User{ID: store.NewID(), Name: "one", Email: "one@example.com", Role: "admin", Enabled: true}
	second := &store.User{ID: store.NewID(), Name: "two", Email: "two@example.com", Role: "admin", Enabled: true}
	for _, u := range []*store.User{first, second} {
		if err := s.store.CreateUser(u); err != nil {
			t.Fatalf("create user: %v", err)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+first.ID,
		strings.NewReader(`{"enabled":false}`))
	s.handleAdminUsersByID(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable second admin: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	stored, err := s.store.GetUserByID(first.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if stored.Enabled {
		t.Error("account still enabled, want disabled")
	}
}

// TestSubscriptionSearchReturnsEmptyArray checks that a search with no hits
// answers with an empty array rather than null. The browser code calls
// items.map() on the result, which throws on null.
func TestSubscriptionSearchReturnsEmptyArray(t *testing.T) {
	s := newTestServer(t)
	admin := &store.User{ID: store.NewID(), Name: "admin", Email: "a@example.com", Role: "admin", Enabled: true}
	if err := s.store.CreateUser(admin); err != nil {
		t.Fatalf("create user: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/subscriptions/search",
		strings.NewReader(`{"query":"nothing-matches-this"}`))
	s.handleAdminSubscriptionSearch(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Items == nil {
		t.Fatalf("items = null, want an empty array")
	}
	if len(payload.Items) != 0 {
		t.Errorf("items = %#v, want empty", payload.Items)
	}
}
