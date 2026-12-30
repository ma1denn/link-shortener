package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type CreateLinkRequest struct {
	URL string `json:"url"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	mux.HandleFunc("POST /api/links", func(w http.ResponseWriter, r *http.Request) {
		var req CreateLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		fmt.Fprintln(w, req.URL)
	})

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
