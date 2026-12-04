package ipmsg

import (
	"sort"
	"sync"
	"time"
)

// Member is a discovered peer on the LAN.
type Member struct {
	Name     string    `json:"name"`
	Group    string    `json:"group"`
	Host     string    `json:"host"`
	IP       string    `json:"ip"`
	Port     int       `json:"port"`
	Absence  bool      `json:"absence"`
	UTF8     bool      `json:"utf8"`
	LastSeen time.Time `json:"lastSeen"`
}

// MemberTable is a concurrency-safe set of peers keyed by ip:port.
type MemberTable struct {
	mu sync.RWMutex
	m  map[string]*memberEntry
}

type memberEntry struct {
	member Member
	miss   int
	pinned bool // discovered via unicast Scan/AddPeer or TCP peer channel
}

func newMemberTable() *MemberTable {
	return &MemberTable{m: make(map[string]*memberEntry)}
}

func (t *MemberTable) key(ip string, port int) string {
	return ip + ":" + itoa(port)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [8]byte
	pos := len(b)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}

// Upsert adds or refreshes a member and reports whether it changed.
func (t *MemberTable) Upsert(m Member) (Member, bool) {
	return t.UpsertWithPinned(m, false)
}

// UpsertWithPinned adds or refreshes a member; once marked pinned (e.g.
// discovered via unicast scan, manual AddPeer, or TCP peer channel), the flag
// is sticky until the member leaves or expires.
func (t *MemberTable) UpsertWithPinned(m Member, pinned bool) (Member, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	k := t.key(m.IP, m.Port)
	cur, ok := t.m[k]
	if !ok {
		cp := m
		cp.LastSeen = time.Now()
		t.m[k] = &memberEntry{member: cp, pinned: pinned}
		return cp, true
	}
	changed := cur.member.Name != m.Name ||
		cur.member.Host != m.Host ||
		cur.member.Absence != m.Absence ||
		cur.member.UTF8 != m.UTF8 ||
		cur.member.Group != m.Group
	cur.member.Name = m.Name
	cur.member.Group = m.Group
	cur.member.Host = m.Host
	cur.member.Absence = m.Absence
	cur.member.UTF8 = m.UTF8
	cur.member.LastSeen = time.Now()
	cur.miss = 0
	if pinned {
		cur.pinned = true
	}
	return cur.member, changed
}

// Remove drops a member.
func (t *MemberTable) Remove(ip string, port int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.m, t.key(ip, port))
}

// List returns all members sorted by name.
func (t *MemberTable) List() []Member {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]Member, 0, len(t.m))
	for _, v := range t.m {
		out = append(out, v.member)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].IP < out[j].IP
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (t *MemberTable) snapshot() []memberEntry {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]memberEntry, 0, len(t.m))
	for _, v := range t.m {
		out = append(out, *v)
	}
	return out
}

// Expire removes members not seen for longer than ttl and returns the count.
func (t *MemberTable) Expire(ttl time.Duration) int {
	return t.ExpireWithPinned(ttl, ttl)
}

// ExpireWithPinned removes non-pinned members after defaultTTL and pinned
// (scanned / manually added / TCP) members after pinnedTTL.
func (t *MemberTable) ExpireWithPinned(defaultTTL, pinnedTTL time.Duration) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for k, v := range t.m {
		age := time.Since(v.member.LastSeen)
		if v.pinned {
			if age > pinnedTTL {
				v.miss++
				// Debounce: mark away only after a few consecutive missed
				// refreshes, not on a single lost probe.
				if v.miss >= 3 && !v.member.Absence {
					v.member.Absence = true
					n++
				}
				// Eventually drop peers that never come back (bound growth).
				if v.miss >= 120 {
					delete(t.m, k)
					n++
				}
			} else {
				v.miss = 0
			}
			continue
		}
		if age > defaultTTL {
			delete(t.m, k)
			n++
		}
	}
	return n
}

// Lookup finds a member by ip:port.
func (t *MemberTable) Lookup(ip string, port int) (Member, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	v, ok := t.m[t.key(ip, port)]
	if !ok {
		return Member{}, false
	}
	return v.member, true
}
