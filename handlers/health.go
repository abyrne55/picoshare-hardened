package handlers

import (
	"fmt"
	"log"
	"net/http"
)

// healthGet reports that the server is accepting requests. Container health
// checks call it without credentials.
func (s *Server) healthGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := fmt.Fprint(w, "OK"); err != nil {
			log.Printf("failed to write health response: %v", err)
		}
	}
}
