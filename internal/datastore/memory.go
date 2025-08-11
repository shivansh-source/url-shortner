package datastore

import (
	"errors"
	"sync"
)

type MemoryStore struct {
	mu    sync.RWMutex
	store map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{store: make(map[string]string)}
}

func (m *MemoryStore) Save(code, url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.store[code]; exists {
		return errors.New("code already exists")
	}
	m.store[code] = url
	return nil
}

func (m *MemoryStore) Get(code string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.store[code]
	if !ok {
		return "", errors.New("not found")
	}
	return url, nil
}
