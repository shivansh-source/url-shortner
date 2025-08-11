package handlers

import (
	"encoding/json"
	"net/http"
	"github.com/shivansh/url-shortner/internal/service"
)

type Handler struct {
	svc *service.URLService
}

func NewHandler(s *service.URLService) *Handler {
	return &Handler{svc: s}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code string `json:"code"`
	Link string `json:"link"`
}

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	code, err := h.svc.Shorten(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp := shortenResponse{
		Code: code,
		Link: r.Host + "/" + code,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]
	original, err := h.svc.Resolve(code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, original, http.StatusFound)
}
