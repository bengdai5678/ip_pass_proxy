package api

import "testing"

func TestParseBridgeEntriesKeepsEveryLine(t *testing.T) {
	got, err := parseBridgeEntries("http://alice:one@proxy-a.example:8080\nsocks5://bob:two@proxy-b.example:1080")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2", len(got))
	}
	if got[0].Name != "proxy-a.example:8080" || got[0].Type != "http" || got[0].Username != "alice" || got[0].Password != "one" {
		t.Errorf("first entry = %#v", got[0])
	}
	if got[1].Name != "proxy-b.example:1080" || got[1].Type != "socks5" || got[1].Username != "bob" || got[1].Password != "two" {
		t.Errorf("second entry = %#v", got[1])
	}
}
