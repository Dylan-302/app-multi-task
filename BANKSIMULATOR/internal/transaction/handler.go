package transaction

import (
	"encoding/json"
	"errors"
	"net/http"

	"app/BANKSIMULATOR/internal/account"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts transaction routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/accounts/{id}/deposit", h.Deposit)
	r.Post("/accounts/{id}/withdraw", h.Withdraw)
	r.Get("/accounts/{id}/transactions", h.GetTransactions)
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

// reqAmount represents the payload expected for deposits and withdrawals
type reqAmount struct {
	Amount float64 `json:"amount"`
}

// Deposit handles POST /accounts/{id}/deposit
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req reqAmount
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	tx, err := h.svc.Deposit(id, req.Amount)
	if err != nil {
		if errors.Is(err, account.ErrAccountNotFound) {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, ErrInvalidAmount) {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, tx)
}

// Withdraw handles POST /accounts/{id}/withdraw
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req reqAmount
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	tx, err := h.svc.Withdraw(id, req.Amount)
	if err != nil {
		if errors.Is(err, ErrInsufficientFunds) || errors.Is(err, ErrInvalidAmount) {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, account.ErrAccountNotFound) {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, tx)
}

// GetTransactions handles GET /accounts/{id}/transactions
func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	txs, err := h.svc.GetTransactions(id)
	if err != nil {
		if errors.Is(err, account.ErrAccountNotFound) {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve transactions")
		return
	}

	if txs == nil {
		txs = []Transaction{}
	}

	respondWithJSON(w, http.StatusOK, txs)
}
