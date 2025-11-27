package main

import (
	"log"
	"net/http"
	"github.com/hashring-cache/internal/server"
)

func main() {
	srv := server.NewServer()

	http.HandleFunc("/set", srv.SetHandler)
	http.HandleFunc("/get", srv.GetHandler)

	log.Println("Starting cache server on port 6969")
	log.Fatal(http.ListenAndServe(":6969", nil))
}