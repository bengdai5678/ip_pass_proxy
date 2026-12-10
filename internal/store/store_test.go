package store

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestClaimPortTakesTheLowestFreePort(t *testing.T) {
	st := newTestStore(t)

	first, err := st.ClaimPort("proxy-1", "user-1", 20000, 20010)
	if err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	if first != 20000 {
		t.Fatalf("got %d, want 20000", first)
	}

	second, err := st.ClaimPort("proxy-2", "user-1", 20000, 20010)
	if err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	if second != 20001 {
		t.Fatalf("got %d, want 20001", second)
	}
}

// TestClaimPortSkipsBlockedPorts proves that a port taken by another process
// never reaches a user.
func TestClaimPortSkipsBlockedPorts(t *testing.T) {
	st := newTestStore(t)

	if err := st.BlockPort(20000); err != nil {
		t.Fatalf("BlockPort: %v", err)
	}
	port, err := st.ClaimPort("proxy-1", "user-1", 20000, 20010)
	if err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	if port != 20001 {
		t.Fatalf("got %d, want 20001", port)
	}

	// A blocked port carries no owner, so it does not count against a user.
	used, err := st.CountUserPorts("user-1")
	if err != nil {
		t.Fatalf("CountUserPorts: %v", err)
	}
	if used != 1 {
		t.Fatalf("got %d, want 1", used)
	}
}

func TestReleasePortFreesTheEntry(t *testing.T) {
	st := newTestStore(t)

	port, err := st.ClaimPort("proxy-1", "user-1", 20000, 20010)
	if err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	if err := st.ReleasePort(port); err != nil {
		t.Fatalf("ReleasePort: %v", err)
	}
	used, err := st.CountUserPorts("user-1")
	if err != nil {
		t.Fatalf("CountUserPorts: %v", err)
	}
	if used != 0 {
		t.Fatalf("got %d, want 0", used)
	}

	next, err := st.ClaimPort("proxy-2", "user-1", 20000, 20010)
	if err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	if next != port {
		t.Fatalf("got %d, want %d", next, port)
	}
}

func TestNextFreePortSkipsTakenEntries(t *testing.T) {
	st := newTestStore(t)

	if _, err := st.ClaimPort("proxy-1", "user-1", 20000, 20010); err != nil {
		t.Fatalf("ClaimPort: %v", err)
	}
	port, err := st.NextFreePort(20000, 20010, "")
	if err != nil {
		t.Fatalf("NextFreePort: %v", err)
	}
	if port != 20001 {
		t.Fatalf("got %d, want 20001", port)
	}
}

func TestNextFreePortReportsAFullPool(t *testing.T) {
	st := newTestStore(t)

	if _, err := st.NextFreePort(20000, 20001, ""); err != nil {
		t.Fatalf("NextFreePort: %v", err)
	}
	if err := st.BlockPort(20000); err != nil {
		t.Fatalf("BlockPort: %v", err)
	}
	if err := st.BlockPort(20001); err != nil {
		t.Fatalf("BlockPort: %v", err)
	}
	if _, err := st.NextFreePort(20000, 20001, ""); err == nil {
		t.Fatal("expected an error for a full pool")
	}
}
