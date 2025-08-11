package datastore

import (
	"errors"
	"sync"
)

// MemoryStore is an in-memory implementation of Store.
type MemoryStore struct {
	mu    sync.RWMutex
	store map[string]string
}

// NewMemoryStore creates a new in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		store: make(map[string]string),
	}
}

// Save stores the code→URL mapping. Errors if code already exists.
func (m *MemoryStore) Save(code, url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.store[code]; exists {
		return errors.New("code already exists")
	}
	m.store[code] = url
	return nil
}

// Get retrieves the URL for a given code. Errors if not found.
func (m *MemoryStore) Get(code string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.store[code]
	if !ok {
		return "", errors.New("not found")
	}
	return url, nil
}
