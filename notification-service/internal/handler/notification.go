package handler

import (
    "encoding/json"
    "net/http"

    "notification_service/internal/service"
)

type NotificationHandler struct {
    service service.NotificationServiceInterface
}

func NewNotificationHandler(service service.NotificationServiceInterface) *NotificationHandler {
    return &NotificationHandler{service: service}
}

type registrationNotificationRequest struct {
    Email     string `json:"email"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
}

type orderCreationNotificationRequest struct {
    Email     string `json:"email"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Title     string `json:"title"`
}

func (h *NotificationHandler) SendRegistrationEmail(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req registrationNotificationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON format", http.StatusBadRequest)
        return
    }

    if err := h.service.SendRegistrationEmail(r.Context(), req.Email, req.FirstName, req.LastName); err != nil {
        if err == service.ErrInvalidEmail || err == service.ErrInvalidFirstName || err == service.ErrInvalidLastName {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Failed to send notification", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *NotificationHandler) SendOrderCreationEmail(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req orderCreationNotificationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON format", http.StatusBadRequest)
        return
    }

    if err := h.service.SendOrderCreationEmail(r.Context(), req.Email, req.FirstName, req.LastName, req.Title); err != nil {
        if err == service.ErrInvalidEmail || err == service.ErrInvalidFirstName || err == service.ErrInvalidLastName {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Failed to send notification", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
