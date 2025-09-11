package handlers

import (
	"deNetTest/internal/model"
	"encoding/json"
	"net/http"
	"strconv"
)

type UserService interface {
	GetUserStatus(id uint) (*model.User, error)
	GetLeaderboard(limit int) ([]model.User, error)
	CompleteTask(id uint) error
	SetReferrer(userID uint, referrerCode string) error
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetUserStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, `{"error": "invalid user id"}`, http.StatusBadRequest)
		return
	}

	user, err := h.service.GetUserStatus(uint(id))
	if err != nil {
		http.Error(w, `{"error": "user not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	users, err := h.service.GetLeaderboard(limit)
	if err != nil {
		http.Error(w, `{"error": "failed to fetch leaderboard"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, `{"error": "invalid user id"}`, http.StatusBadRequest)
		return
	}

	err = h.service.CompleteTask(uint(id))
	if err != nil {
		http.Error(w, `{"error": "task completion failed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "task completed",
		"reward":  100,
	})
}

func (h *UserHandler) SetReferrer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReferralCode string `json:"referral_code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ReferralCode == "" {
		http.Error(w, `{"error": "referral_code is required"}`, http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value("userID").(uint)
	if !ok {
		http.Error(w, `{"error": "invalid token"}`, http.StatusUnauthorized)
		return
	}

	err := h.service.SetReferrer(userID, req.ReferralCode)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "referrer set successfully",
	})
}
