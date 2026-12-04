package auth

import (
	"errors"
	"time"

	"cove/backend/internal/models"
)

// When several servers share one database each keeps its own cache of sessions, and the database is the truth. A
// session unknown to the cache is looked up there; revocations are announced to the other servers; and an entry is
// checked against the database again when it is older than sharedMaxAge or announcements may have been missed.

// SharedSessions is what a SessionStore needs, beyond SessionPersister, from a database other servers also use.
type SharedSessions interface {
	GetSession(tokenHash string) (*models.Session, error)
	// UpdateSession writes a session only if it still exists, so a late write cannot bring back a revoked one.
	UpdateSession(s *models.Session) (bool, error)
}

// SessionChange is an announcement from one server's session store to the others'. It holds token hashes, never
// tokens.
type SessionChange struct {
	Revoked []string `json:"revoked,omitempty"`
	Changed []string `json:"changed,omitempty"`
}

// sharedMaxAge bounds how long a cached session is trusted without looking at the database, in case an announcement
// was lost.
const sharedMaxAge = time.Minute

type sharing struct {
	db       SharedSessions
	synced   func() bool
	announce func(SessionChange)
}

// Share makes the store one of several over a shared database. synced reports whether announcements from the other
// servers are arriving; while it is false every use of a session is checked against the database. Call once, before
// serving.
func (ss *SessionStore) Share(db SharedSessions, synced func() bool, announce func(SessionChange)) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.shared = &sharing{db: db, synced: synced, announce: announce}
	ss.revoked = map[string]time.Time{}
}

// Apply takes in another server's announcement.
func (ss *SessionStore) Apply(c SessionChange) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if ss.shared == nil {
		return
	}
	now := time.Now()
	for k, at := range ss.revoked {
		if now.Sub(at) > sharedMaxAge {
			delete(ss.revoked, k)
		}
	}
	for _, k := range c.Revoked {
		delete(ss.sessions, k)
		delete(ss.persistAt, k)
		// A lookup that read the database just before the revocation must not put the session back.
		ss.revoked[k] = now
	}
	for _, k := range c.Changed {
		if s, ok := ss.sessions[k]; ok {
			s.verified = time.Time{}
		}
	}
}

// Invalidate has every cached session checked against the database before it is used again, for use after
// announcements may have been missed.
func (ss *SessionStore) Invalidate() {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	for _, s := range ss.sessions {
		s.verified = time.Time{}
	}
}

func (ss *SessionStore) announceRevoked(keys ...string) {
	if ss.shared != nil && len(keys) > 0 {
		ss.shared.announce(SessionChange{Revoked: keys})
	}
}

var errUnknownSession = errors.New("auth: invalid session token")

func (ss *SessionStore) fresh(s Session, now time.Time) bool {
	return ss.shared.synced() && now.Sub(s.verified) < sharedMaxAge
}

// reload reads one session from the shared database into the cache. A session the database no longer has is dropped;
// any other failure is an error and the session is not usable until the database answers.
func (ss *SessionStore) reload(key string) (Session, error) {
	m, err := ss.shared.db.GetSession(key)
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if err != nil || m == nil || m.ID == "" {
		if err == nil || isNotFound(err) {
			delete(ss.sessions, key)
			delete(ss.persistAt, key)
		}
		return Session{}, errUnknownSession
	}
	if _, gone := ss.revoked[key]; gone {
		return Session{}, errUnknownSession
	}
	return *ss.cacheLocked(key, m), nil
}

// cacheLocked stores a database record in the cache, keeping what only this process knows about the entry.
func (ss *SessionStore) cacheLocked(key string, m *models.Session) *Session {
	s := sessionFromModel(m)
	s.verified = time.Now()
	if old, ok := ss.sessions[key]; ok {
		s.seq = old.seq
		if old.LastActiveAt.After(s.LastActiveAt) {
			s.LastActiveAt = old.LastActiveAt
		}
	} else {
		ss.persistAt[key] = m.LastActiveAt
	}
	ss.sessions[key] = s
	return s
}

// refreshAll brings the cache in line with the database before an operation that must see every session of a user,
// wherever it was created.
func (ss *SessionStore) refreshAll() {
	if ss.shared == nil {
		return
	}
	ss.mu.RLock()
	before := make([]string, 0, len(ss.sessions))
	for k := range ss.sessions {
		before = append(before, k)
	}
	ss.mu.RUnlock()
	saved, err := ss.persister.ListSessions()
	if err != nil {
		return // keep what is known
	}
	ss.mu.Lock()
	defer ss.mu.Unlock()
	found := make(map[string]bool, len(saved))
	for _, m := range saved {
		if m == nil || m.ID == "" {
			continue
		}
		found[m.Token] = true
		if _, gone := ss.revoked[m.Token]; !gone {
			ss.cacheLocked(m.Token, m)
		}
	}
	// Only entries that were cached before the database was read: a newer one was created meanwhile.
	for _, k := range before {
		if !found[k] {
			delete(ss.sessions, k)
			delete(ss.persistAt, k)
		}
	}
}
