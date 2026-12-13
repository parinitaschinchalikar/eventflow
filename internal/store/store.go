package store

import "context"

// Store is where events are saved and read from.
// MemoryStore implements it now; a Postgres version comes later.
type Store interface {
	Save(ctx context.Context, e Event) error
	List(ctx context.Context, level string, limit int) ([]Event, error)
}