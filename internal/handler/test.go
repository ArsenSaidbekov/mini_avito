package handler

import (
	"net/http"
	"context"
)

type TestServiceInterface interface {
	GetTest(ctx context.Context) (string, error)
}

type TestHandler struct {
	service TestServiceInterface
}

func NewTestHandler(svc TestServiceInterface) *TestHandler {
	return &TestHandler{service: svc}
}

func (h *TestHandler) GetTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.service.GetTest(r.Context())
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
