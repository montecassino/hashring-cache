package server

import (
	"fmt"
	"net/http"
	"github.com/hashring-cache/internal/cache"
)

type Server struct {
	store *cache.Cache
}

func NewServer() *Server {
	return &Server{
		store: cache.NewCache(),
	}
}

func (s *Server) SetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	value := r.URL.Query().Get("value")

	if key == "" {
		http.Error(w, "Missing key parameter", http.StatusBadRequest)
		return
	}

	s.store.Set(key, value)
	fmt.Fprintln(w, "OK")
}

func (s *Server) GetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	value, exists := s.store.Get(key)

	if !exists {
		http.Error(w, "MISS", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(value))
}