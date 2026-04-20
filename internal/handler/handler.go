package handler

import (
	"net/http"
)

type Handler struct {
	testHandler   *TestHandler
	databaseHandler *DataBaseHandler
}

func NewHandler (testHandler *TestHandler, databaseHandler *DataBaseHandler) *Handler {
	return &Handler {
		testHandler: testHandler,
		databaseHandler: databaseHandler,
	}
}

func (h *Handler) InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/test", h.testHandler.GetTest)
	mux.HandleFunc("/dbtest", h.databaseHandler.PostDBTest)
	mux.HandleFunc("/messages", h.databaseHandler.GetAllMessages)
	
	return mux
}