package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/arthvm/better-go/auth"
)

type AuthStatus string

var (
	SuccessAuth AuthStatus = "success"
)

type AuthResponse struct {
	Status  AuthStatus `json:"status"`
	Message string     `json:"message"`
	User    *auth.User `json:"user"`
}

func AuthHandler(w http.ResponseWriter, r *http.Request) {
	user, err := auth.UserFromRequest(r)
	if err != nil {
		slog.Error("failed to get user", slog.Any("error", err))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		errorMessage := "Authentication failed"

		errorResponse := ErrorResponse{
			Error: errorMessage,
		}

		json.NewEncoder(w).Encode(errorResponse)
		return
	}

	response := AuthResponse{
		Status:  SuccessAuth,
		Message: "Token is valid",
		User:    &user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
