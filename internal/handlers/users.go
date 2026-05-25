package handlers

import (
	"log/slog"
	"net/http"

	"github.com/brunofilhorj/go-webapi-example/internal/helpers"
)

type user struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type createUserRequest struct {
	Name string `json:"name"`
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	users := []user{
		{ID: 1, Name: "Donald Trump"},
		{ID: 2, Name: "Elon Musk"},
	}

	if err := helpers.EncodeJSON(w, http.StatusOK, users); err != nil {
		slog.Error("failed to encode users response", "error", err)
	}
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	body, err := helpers.DecodeJSON[createUserRequest](w, r)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		slog.Error("invalid json", "error", err)
		return
	}

	response := map[string]any{
		"message": "user created",
		"name":    body.Name,
	}

	if err := helpers.EncodeJSON(w, http.StatusCreated, response); err != nil {
		slog.Error("failed to encode create user response", "error", err)
	}
}
