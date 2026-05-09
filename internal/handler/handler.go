package handler

import (
	"net/http"
)

type Handler struct {
	testHandler     *TestHandler
	databaseHandler *DataBaseHandler
	authHandler     *AuthHandler
	orderHandler    *OrderHandler
}

func NewHandler(
	testHandler *TestHandler,
	databaseHandler *DataBaseHandler,
	authHandler *AuthHandler,
	orderHandler *OrderHandler,
) *Handler {
	return &Handler{
		testHandler:     testHandler,
		databaseHandler: databaseHandler,
		authHandler:     authHandler,
		orderHandler:    orderHandler,
	}
}

func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/test", h.testHandler.GetTest)
	mux.HandleFunc("/dbtest", h.databaseHandler.PostDBTest)
	mux.HandleFunc("/messages", h.databaseHandler.GetAllMessages)
	mux.HandleFunc("/register", h.authHandler.Register)
	mux.HandleFunc("/login", h.authHandler.Login)

	// /orders маршрутизируется по методу:
	// POST /orders            → создать объявление
	// GET  /orders?user_id=N  → список объявлений пользователя
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			h.orderHandler.GetOrders(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return mux
}
