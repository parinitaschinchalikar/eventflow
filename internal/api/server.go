package api

import (
	"net/http"

	"github.com/parinitaschinchalikar/eventflow/internal/store"
)

type Server struct {
	store store.Store
}

func NewServer(s store.Store) *Server {
	return &Server{store: s}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
// 	mux.HandleFunc("POST /events", s.handleCreateEvent)
// 	mux.HandleFunc("GET /events", s.handleListEvents)
	return mux
}