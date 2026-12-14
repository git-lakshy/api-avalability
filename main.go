package main

import (
	"log"
	"net/http"
	"os"
)

func newRouter() http.Handler {
	mux :=http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/v1/slots", generateSlotsHandler)
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == ""{
		port = "8080"
	}

	addr := ":" + port
	log.Printf("API is listening on %s", addr)
	if err := http.ListenAndServe(addr, newRouter()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}