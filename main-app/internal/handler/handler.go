package handler

import (
	"net/http"

	"mini_avito/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	testHandler     *TestHandler
	databaseHandler *DataBaseHandler
	authHandler     *AuthHandler
	orderHandler    *OrderHandler
	jwtSecret       string
}

func NewHandler(
	testHandler *TestHandler,
	databaseHandler *DataBaseHandler,
	authHandler *AuthHandler,
	orderHandler *OrderHandler,
	jwtSecret string,
) *Handler {
	return &Handler{
		testHandler:     testHandler,
		databaseHandler: databaseHandler,
		authHandler:     authHandler,
		orderHandler:    orderHandler,
		jwtSecret:       jwtSecret,
	}
}

func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/test", h.testHandler.GetTest)
	mux.HandleFunc("/dbtest", h.databaseHandler.PostDBTest)
	mux.HandleFunc("/messages", h.databaseHandler.GetAllMessages)
	mux.HandleFunc("/register", h.authHandler.Register)
	mux.HandleFunc("/login", h.authHandler.Login)

	authMW := middleware.AuthMiddleware(h.jwtSecret)

	// POST /orders  — создать объявление
	// GET  /orders  — получить свои объявления
	ordersHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			h.orderHandler.GetOrders(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.Handle("/orders", authMW(ordersHandler))

	// /orders/{id}          GET    — получить объявление по id
	// /orders/{id}/status   PATCH  — изменить статус
	mux.Handle("/orders/", authMW(http.HandlerFunc(h.orderHandler.HandleOrderItem)))

	// GET /feed?limit=20&offset=0 — лента активных объявлений всех других пользователей
	mux.Handle("/feed", authMW(http.HandlerFunc(h.orderHandler.GetFeed)))

	// Prometheus metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	return mux
}
