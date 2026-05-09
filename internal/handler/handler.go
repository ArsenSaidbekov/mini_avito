package handler

import (
	"net/http"
)

type Handler struct {
	testHandler     *TestHandler
	databaseHandler *DataBaseHandler
	authHandler     *AuthHandler
}

func NewHandler(testHandler *TestHandler, databaseHandler *DataBaseHandler, authHandler *AuthHandler) *Handler {
	return &Handler{
		testHandler:     testHandler,
		databaseHandler: databaseHandler,
		authHandler:     authHandler,
	}
}

func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/test", h.testHandler.GetTest)
	mux.HandleFunc("/dbtest", h.databaseHandler.PostDBTest)
	mux.HandleFunc("/messages", h.databaseHandler.GetAllMessages)
	mux.HandleFunc("/register", h.authHandler.Register)
	mux.HandleFunc("/login", h.authHandler.Login)

	return mux
}
