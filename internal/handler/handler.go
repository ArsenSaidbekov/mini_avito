package handler

import (
	"net/http"

	"mini_avito/internal/service"
)

// Handler держит ссылку на сервис через интерфейс.
type Handler struct {
	service service.TestService
}

// NewHandler — конструктор. Принимает интерфейс сервиса (dependency injection).
func NewHandler(svc service.TestService) *Handler {
	return &Handler{service: svc}
}

// InitRoutes регистрирует все маршруты и возвращает готовый ServeMux.
func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/test", h.test)
	return mux
}

// test — обработчик GET /test.
func (h *Handler) test(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.service.GetTest()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
