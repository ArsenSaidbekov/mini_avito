package handler

import (
	"context"
	"encoding/json"
	"net/http"
)

type DataBaseServiceInterface interface {
	PostDBTest(ctx context.Context, message string) error
    GetAllMessages(ctx context.Context) ([]string, error)
}

type DataBaseHandler struct {
	service DataBaseServiceInterface
}

func NewDataBaseHandler(service DataBaseServiceInterface) *DataBaseHandler {
	return &DataBaseHandler{service: service}
}

func (h *DataBaseHandler) PostDBTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
	}

	var req struct {
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
        return
	}

	if req.Message == "" {
        http.Error(w, "Message cannot be empty", http.StatusBadRequest)
        return
    }

	err := h.service.PostDBTest(r.Context(), req.Message)
    if err != nil {
        if err.Error() == "Inapropriate length of message (1 <= message <= 1000)" {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        http.Error(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{
        "status":  "ok",
        "message": "Message saved successfully",
    })
}

func (h *DataBaseHandler) GetAllMessages(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    messages, err := h.service.GetAllMessages(r.Context())
    if err != nil {
        http.Error(w, "Failed to get messages", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "messages": messages,
        "count":    len(messages),
    })
}