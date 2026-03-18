package account

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts account routes to the router
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/accounts", h.CreateAccount)
	r.Get("/accounts", h.GetAccounts)
	r.Get("/accounts/{id}", h.GetAccount)
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"data": payload})
}

// CreateAccount handles POST /accounts
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Owner string `json:"owner"`
		Type  string `json:"type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	acc, err := h.svc.CreateAccount(req.Owner, req.Type)
	if err != nil {
		if errors.Is(err, ErrInvalidType) {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, acc)
}

// GetAccounts handles GET /accounts
func (h *Handler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	accs, err := h.svc.GetAccounts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve accounts")
		return
	}

	// Handle nil slice safely
	if accs == nil {
		accs = []Account{}
	}

	respondWithJSON(w, http.StatusOK, accs)
}

// GetAccount handles GET /accounts/{id}
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	
	acc, err := h.svc.GetAccount(id)
	if err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve account")
		return
	}

	respondWithJSON(w, http.StatusOK, acc)
}
