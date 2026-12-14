package main

import (
	"log"
	"net/http"
	"os"
	"time"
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

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      newRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("API is listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}