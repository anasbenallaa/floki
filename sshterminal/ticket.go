package sshterminal

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"sync"
	"time"
)

const DefaultTicketTTL = 30 * time.Second

type ticketEntry struct {
	userID    int64
	serverID  int64
	sessionID string
	expiresAt time.Time
}

// TicketStore issues and consumes short-lived, single-use WebSocket connection tickets.
type TicketStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	tickets map[[32]byte]ticketEntry
}

func NewTicketStore(ttl time.Duration) *TicketStore {
	if ttl <= 0 {
		ttl = DefaultTicketTTL
	}
	return &TicketStore{
		ttl:     ttl,
		now:     time.Now,
		tickets: make(map[[32]byte]ticketEntry),
	}
}

// SetClock overrides the clock for tests.
func (s *TicketStore) SetClock(fn func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn == nil {
		s.now = time.Now
	} else {
		s.now = fn
	}
}

// Issue creates a single-use ticket bound to userID, serverID, and the caller's sessionID.
func (s *TicketStore) Issue(userID, serverID int64, sessionID string) (string, time.Time, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(token))

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	s.pruneLocked(now)
	exp := now.Add(s.ttl)
	s.tickets[hash] = ticketEntry{
		userID:    userID,
		serverID:  serverID,
		sessionID: sessionID,
		expiresAt: exp,
	}
	return token, exp, nil
}

// Consume validates and immediately deletes the ticket so it can never be reused.
func (s *TicketStore) Consume(token string, userID, serverID int64, sessionID string) bool {
	if token == "" {
		return false
	}
	hash := sha256.Sum256([]byte(token))

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	entry, ok := s.tickets[hash]
	delete(s.tickets, hash)
	s.pruneLocked(now)

	if !ok {
		return false
	}
	if !now.Before(entry.expiresAt) {
		return false
	}
	return entry.userID == userID && entry.serverID == serverID && entry.sessionID == sessionID
}

func (s *TicketStore) pruneLocked(now time.Time) {
	for k, v := range s.tickets {
		if !now.Before(v.expiresAt) {
			delete(s.tickets, k)
		}
	}
}
