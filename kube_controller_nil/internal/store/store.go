package store

import (
	"sync"

	"kube_controller_nil/internal/api"
)

// Store is a simple in-memory cache.
type Store struct {
	mu   sync.RWMutex
	data map[string]*api.Service
}

// New creates a new store.
func New() *Store {
	return &Store{data: make(map[string]*api.Service)}
}

// Get returns the service for a key.
func (s *Store) Get(key string) *api.Service {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[key]
}

// Put inserts or updates a service.
func (s *Store) Put(key string, svc *api.Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = svc
}

// Delete removes a service.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}
