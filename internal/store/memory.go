package store

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu     sync.Mutex
	events []Event
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) Save(ctx context.Context, e Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.events = append(m.events, e)
	return nil
}

// List returns events newest first. An empty level means all levels.
// A limit of 0 or less means no limit.
func (m *MemoryStore) List(ctx context.Context, level string, limit int) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]Event, 0)
	for i := len(m.events) - 1; i >= 0; i-- {
		if limit > 0 && len(result) >= limit {
			break
		}
		e := m.events[i]
		if level != "" && e.Level != level {
			continue
		}
		result = append(result, e)
	}
	return result, nil
}

// Compile-time check: MemoryStore must satisfy Store.
var _ Store = (*MemoryStore)(nil)