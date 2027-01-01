package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ma1denn/link-shortener/internal/link"
)

func main() {
	mux := http.NewServeMux()
	fmt.Println("Server is running on http://127.0.0.1:8080")
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	repo := link.NewMemoryRepository()
	service := link.NewService(repo)
	handler := link.NewHandler(service)

	mux.HandleFunc("GET /{code}", handler.Redirect)

	mux.HandleFunc("POST /api/links", handler.Create)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))

}
