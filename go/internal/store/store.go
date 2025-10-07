package store

import (
	"sync"
	"time"
)

type Paste struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Language  string `json:"language"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
	Passcode  string `json:"-"`
}

type Store struct {
	m   map[string]Paste
	mu  sync.RWMutex
}

func New() *Store {
	s := &Store{m: make(map[string]Paste)}
	go s.pruneLoop()
	return s
}

func (s *Store) Set(p Paste) {
	s.mu.Lock()
	s.m[p.ID] = p
	s.mu.Unlock()
}

func (s *Store) Get(id string) (Paste, bool) {
	s.mu.RLock()
	p, ok := s.m[id]
	s.mu.RUnlock()
	if !ok {
		return Paste{}, false
	}
	if p.ExpiresAt > 0 && time.Now().UnixMilli() > p.ExpiresAt {
		s.Delete(id)
		return Paste{}, false
	}
	return p, true
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	delete(s.m, id)
	s.mu.Unlock()
}

func (s *Store) pruneLoop() {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for range t.C {
		now := time.Now().UnixMilli()
		s.mu.Lock()
		for id, p := range s.m {
			if p.ExpiresAt > 0 && now > p.ExpiresAt {
				delete(s.m, id)
			}
		}
		s.mu.Unlock()
	}
}
