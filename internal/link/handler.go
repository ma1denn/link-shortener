package link

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type CreateLinkRequest struct {
	URL string `json:"url"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	code, err := h.service.Create(req.URL)
	if err != nil {
		http.Error(w, "failed to create link", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, code)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	url, ok := h.service.Resolve(code)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)

}
