package main

import (
	"log"
	"net/http"
	"time"

	"github.com/parinitaschinchalikar/eventflow/internal/api"
	"github.com/parinitaschinchalikar/eventflow/internal/config"
	"github.com/parinitaschinchalikar/eventflow/internal/store"
)

func main() {
	cfg := config.Load()
	st := store.NewMemoryStore()
	srv := api.NewServer(st)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", httpServer.Addr)
	log.Fatal(httpServer.ListenAndServe())
}