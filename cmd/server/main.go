package main

import (
	"fmt"
	"log"
	"net/http"
	"github.com/hashring-cache/internal/cache"
)

var cacheStore *cache.Cache

func setHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	value := r.URL.Query().Get("value")

	if key == "" {
		http.Error(w, "Missing key parameter", http.StatusMethodNotAllowed)
		return
	}

	cacheStore.Set(key, value)
	fmt.Fprintf(w, "OK")
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")

	value, exists := cacheStore.Get(key)

	if !exists {
		http.Error(w, "MISS", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(value))
}

func main() {
	cacheStore = cache.NewCache()
	http.HandleFunc("/set", setHandler)
	http.HandleFunc("/get", getHandler)

	log.Println("Starting cache server on port 6969")
	log.Fatal(http.ListenAndServe(":6969", nil))
}