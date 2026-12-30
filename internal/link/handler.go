package link

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type CreateLinkRequest struct {
	URL string `json:"url"`
}

func Create(w http.ResponseWriter, r *http.Request) {
	var req CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, req.URL)
}
