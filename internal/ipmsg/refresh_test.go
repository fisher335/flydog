package ipmsg

import (
	"testing"
	"time"
)

// A peer found by a unicast scan only answers unicast announcements, so it must
// be refreshed periodically; otherwise Expire drops it after the idle TTL and
// the user disappears from the list again.
func TestRefreshMembersKeepsScannedPeer(t *testing.T) {
	bPort := freePort(t)
	b := New(Config{Name: "peer", Host: "hb", Port: bPort, TCPPort: freePort(t)}, Callbacks{})
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	defer b.Stop()

	aPort := freePort(t)
	a := New(Config{Name: "scanner", Host: "ha", Port: aPort, TCPPort: freePort(t)}, Callbacks{})
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer a.Stop()

	// Simulate a member discovered by a scan, last seen long enough ago to be
	// due for a refresh.
	a.members.Upsert(Member{Name: "peer", Host: "hb", IP: "127.0.0.1", Port: bPort})
	stale := time.Now().Add(-time.Minute)
	key := a.members.key("127.0.0.1", bPort)
	a.members.mu.Lock()
	a.members.m[key].LastSeen = stale
	a.members.mu.Unlock()

	a.refreshMembers()

	deadline := time.Now().Add(3 * time.Second)
	for {
		if m, ok := a.members.Lookup("127.0.0.1", bPort); ok && m.LastSeen.After(stale) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("member was not refreshed by the unicast announcement")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
