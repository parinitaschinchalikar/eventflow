package store

import "time"

type Event struct {
    ID         string    `json:"id"`
    Source     string    `json:"source"`
    Level      string    `json:"level"`
    Message    string    `json:"message"`
    OccurredAt time.Time `json:"timestamp"`
    CreatedAt  time.Time `json:"created_at"`
}