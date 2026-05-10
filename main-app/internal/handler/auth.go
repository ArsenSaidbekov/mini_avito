package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"mini_avito/internal/service"
)

// AuthServiceInterface — что handler ожидает от сервиса аутентификации.
type AuthServiceInterface interface {
    Register(ctx context.Context, email, firstName, lastName, password string) (int, error)
    Login(ctx context.Context, email, password string) (string, error)
}

type AuthHandler struct {
    service AuthServiceInterface
}

func NewAuthHandler(svc AuthServiceInterface) *AuthHandler {
    return &AuthHandler{service: svc}
}

type registerRequest struct {
    Email     string `json:"email"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Password  string `json:"password"`
}

type loginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Register обрабатывает POST /register.
// Принимает {"email","first_name","last_name","password"}, создаёт пользователя в БД.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req registerRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON format", http.StatusBadRequest)
        return
    }

    id, err := h.service.Register(r.Context(), req.Email, req.FirstName, req.LastName, req.Password)
    if err != nil {
        switch {
        case errors.Is(err, service.ErrInvalidEmail),
            errors.Is(err, service.ErrInvalidFirstName),
            errors.Is(err, service.ErrInvalidLastName),
            errors.Is(err, service.ErrInvalidPassword):
            http.Error(w, err.Error(), http.StatusBadRequest)
        case errors.Is(err, service.ErrEmailTaken):
            http.Error(w, err.Error(), http.StatusConflict)
        default:
            http.Error(w, "Internal server error", http.StatusInternalServerError)
        }
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": "ok",
        "id":     id,
    })
}

// Login обрабатывает POST /login.
// Принимает {"email","password"}, возвращает {"token": "..."}.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req loginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON format", http.StatusBadRequest)
        return
    }

    token, err := h.service.Login(r.Context(), req.Email, req.Password)
	})
}
