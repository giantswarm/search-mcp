package auth

import (
	"sync"
	"time"
)

// loginStateTTL is how long a person has to complete a sign-in.
const loginStateTTL = 10 * time.Minute

// loginStateStore holds the OAuth state values of the sign-ins in progress. It
// is safe for concurrent use.
type loginStateStore struct {
	mu        sync.Mutex
	expiresAt map[string]time.Time // state -> expiry
}

func newLoginStateStore() *loginStateStore {
	return &loginStateStore{expiresAt: make(map[string]time.Time)}
}

// add stores state for loginStateTTL and removes the expired states.
func (s *loginStateStore) add(state string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for stored, expiresAt := range s.expiresAt {
		if !now.Before(expiresAt) {
			delete(s.expiresAt, stored)
		}
	}
	s.expiresAt[state] = now.Add(loginStateTTL)
}

// consume removes state and reports whether it was stored and not expired. A
// state is valid once.
func (s *loginStateStore) consume(state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiresAt, stored := s.expiresAt[state]
	delete(s.expiresAt, state)
	return stored && time.Now().Before(expiresAt)
}
