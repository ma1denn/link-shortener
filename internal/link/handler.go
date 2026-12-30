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

	code, err := generateCode()
	if err != nil {
		http.Error(w, "Failed to generate code", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, code)
}
