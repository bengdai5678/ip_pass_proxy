package store

import (
	"testing"
	"time"
)

// seedProxy inserts a proxy record that the partial updates can be applied to.
func seedProxy(t *testing.T, st *Store, id string) *Proxy {
	t.Helper()
	now := time.Now()
	p := &Proxy{
		ID: id, UserID: "user-1", Name: "origin", Type: "http",
		Server: "127.0.0.1", Port: 8080, Username: "u", Password: "p",
		Enabled: true, EndpointUsername: "ep", EndpointPassword: "ep",
		Status: "pending", CreatedAt: now, EndpointMode: "shared",
	}
	if err := st.CreateProxy(p); err != nil {
		t.Fatalf("CreateProxy: %v", err)
	}
	return p
}

// TestUpdateProxyCheckKeepsTheOtherColumns proves that a health check does
// not carry the record it read back into the row.
//
// The check runs in the background while the user works on the same proxy. If
// the check wrote the whole row back, the stop and the allocated port it
// saw in its snapshot would be restored — and the pool would keep a port
// that the record no longer points at.
func TestUpdateProxyCheckKeepsTheOtherColumns(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	// The state the user produces while the check is running.
	port := 20111
	allocated := time.Now()
	if err := st.UpdateProxyEnabled("proxy-1", false); err != nil {
		t.Fatalf("UpdateProxyEnabled: %v", err)
	}
	if err := st.UpdateProxyPort("proxy-1", &port, "leased", &allocated, &allocated, nil, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}

	// The check reports its result on the record it read earlier.
	checked := time.Now()
	if err := st.UpdateProxyCheck("proxy-1", "ready", "", 42, "203.0.113.7", &checked, ""); err != nil {
		t.Fatalf("UpdateProxyCheck: %v", err)
	}

	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got == nil {
		t.Fatal("the proxy disappeared")
	}
	if got.Enabled {
		t.Fatal("the check restored the proxy that the user had stopped")
	}
	if got.LocalPort == nil || *got.LocalPort != port {
		t.Fatalf("the check dropped the allocated port: %+v", got.LocalPort)
	}
	if got.Status != "ready" || got.LatencyMs != 42 || got.ExitIP != "203.0.113.7" {
		t.Fatalf("the check did not write its own columns: %+v", got)
	}
	if got.LastCheckedAt == nil || got.LastCheckedAt.Unix() != checked.Unix() {
		t.Fatalf("the check did not write the moment of the probe: %+v", got.LastCheckedAt)
	}
}

// TestUpdateProxyEnabledKeepsTheOtherColumns proves that stopping a proxy
// touches the enabled flag alone.
func TestUpdateProxyEnabledKeepsTheOtherColumns(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	if err := st.UpdateProxyEnabled("proxy-1", false); err != nil {
		t.Fatalf("UpdateProxyEnabled: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Enabled {
		t.Fatal("the proxy is still enabled")
	}
	if got.Name != "origin" || got.Server != "127.0.0.1" || got.Port != 8080 {
		t.Fatalf("the stop changed the other fields: %+v", got)
	}
	if got.Status != "pending" {
		t.Fatalf("the stop changed the status: %+v", got.Status)
	}
}

// TestUpdateProxyPortKeepsTheOtherColumns proves that an allocation touches
// the port columns alone.
func TestUpdateProxyPortKeepsTheOtherColumns(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	now := time.Now()
	port := 20222
	if err := st.UpdateProxyPort("proxy-1", &port, "leased", &now, &now, nil, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.LocalPort == nil || *got.LocalPort != port {
		t.Fatalf("the port was not written: %+v", got.LocalPort)
	}
	if got.EndpointMode != "leased" {
		t.Fatalf("the mode was not written: %+v", got.EndpointMode)
	}
	if got.PortAllocatedAt == nil || got.PortLastUsedAt == nil {
		t.Fatalf("the moments were not written: %+v", got)
	}
	if got.PortReleasedAt != nil {
		t.Fatalf("the release moment was not cleared: %+v", got.PortReleasedAt)
	}
	if !got.Enabled || got.Name != "origin" || got.Status != "pending" {
		t.Fatalf("the allocation changed the other fields: %+v", got)
	}
}

// TestUpdateProxyPortClearsThePort proves that a release clears the port of
// the record, so that the pool and the record agree again.
func TestUpdateProxyPortClearsThePort(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	now := time.Now()
	port := 20333
	if err := st.UpdateProxyPort("proxy-1", &port, "leased", &now, &now, nil, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}
	if err := st.UpdateProxyPort("proxy-1", nil, "shared", &now, &now, &now, "", false); err != nil {
		t.Fatalf("UpdateProxyPort: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.LocalPort != nil {
		t.Fatalf("the port was not cleared: %+v", *got.LocalPort)
	}
	if got.PortReleasedAt == nil {
		t.Fatal("the release moment was not written")
	}
	if got.EndpointMode != "shared" {
		t.Fatalf("the mode was not written: %+v", got.EndpointMode)
	}
}

// TestUpdateProxyTrafficKeepsTheOtherColumns proves that the traffic counter
// is written on its own.
func TestUpdateProxyTrafficKeepsTheOtherColumns(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	if err := st.UpdateProxyTraffic("proxy-1", 4096); err != nil {
		t.Fatalf("UpdateProxyTraffic: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.TrafficBytes != 4096 {
		t.Fatalf("the traffic was not written: %+v", got.TrafficBytes)
	}
	if got.Name != "origin" || !got.Enabled {
		t.Fatalf("the traffic changed the other fields: %+v", got)
	}
}

// TestUpdateProxyCheckWritesTheProtocolOnlyWhenItKnowsOne proves that a
// check without a detected protocol leaves the stored protocol alone.
func TestUpdateProxyCheckWritesTheProtocolOnlyWhenItKnowsOne(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	now := time.Now()
	if err := st.UpdateProxyCheck("proxy-1", "error", "boom", 0, "", &now, ""); err != nil {
		t.Fatalf("UpdateProxyCheck: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Type != "http" {
		t.Fatalf("the check erased the protocol: %+v", got.Type)
	}
	if got.Status != "error" || got.LastError != "boom" {
		t.Fatalf("the check did not write its own columns: %+v", got)
	}

	if err := st.UpdateProxyCheck("proxy-1", "ready", "", 7, "203.0.113.9", &now, "socks5"); err != nil {
		t.Fatalf("UpdateProxyCheck: %v", err)
	}
	got, err = st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Type != "socks5" {
		t.Fatalf("the detected protocol was not written: %+v", got.Type)
	}
}

// TestUpdateProxyDetailsKeepsTheProtocolWhenItIsNotGiven proves that an edit
// of another field does not erase the protocol.
func TestUpdateProxyDetailsKeepsTheProtocolWhenItIsNotGiven(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	if err := st.UpdateProxyDetails("proxy-1", "renamed", "10.0.0.1", 1080, "u2", "p2", nil); err != nil {
		t.Fatalf("UpdateProxyDetails: %v", err)
	}
	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Type != "http" {
		t.Fatalf("the edit erased the protocol: %+v", got.Type)
	}
	if got.Name != "renamed" || got.Server != "10.0.0.1" || got.Port != 1080 {
		t.Fatalf("the edit did not write the fields: %+v", got)
	}
	if !got.Enabled {
		t.Fatal("the edit stopped the proxy")
	}

	kind := "socks5h"
	if err := st.UpdateProxyDetails("proxy-1", "renamed", "10.0.0.1", 1080, "u2", "p2", &kind); err != nil {
		t.Fatalf("UpdateProxyDetails: %v", err)
	}
	got, err = st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Type != "socks5h" {
		t.Fatalf("the protocol was not written: %+v", got.Type)
	}
}

// TestConcurrentPartialUpdatesKeepEveryColumn proves that the partial
// updates do not lose one another when they run at the same time.
//
// Every writer owns its own columns, so a stop, an allocation and a check
// that overlap leave a record that carries all three.
func TestConcurrentPartialUpdatesKeepEveryColumn(t *testing.T) {
	st := newTestStore(t)
	seedProxy(t, st, "proxy-1")

	port := 20444
	now := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 50; i++ {
			_ = st.UpdateProxyCheck("proxy-1", "ready", "", i, "203.0.113.1", &now, "")
		}
	}()
	go func() {
		for i := 0; i < 50; i++ {
			_ = st.UpdateProxyEnabled("proxy-1", false)
		}
	}()
	go func() {
		for i := 0; i < 50; i++ {
			_ = st.UpdateProxyPort("proxy-1", &port, "leased", &now, &now, nil, "", false)
		}
	}()
	<-done

	got, err := st.GetProxy("proxy-1")
	if err != nil {
		t.Fatalf("GetProxy: %v", err)
	}
	if got.Enabled {
		t.Fatal("the stop was lost")
	}
	if got.LocalPort == nil || *got.LocalPort != port {
		t.Fatalf("the allocation was lost: %+v", got.LocalPort)
	}
	if got.Status != "ready" {
		t.Fatalf("the check was lost: %+v", got.Status)
	}
}
