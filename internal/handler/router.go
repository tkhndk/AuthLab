package handler

import "net/http"

func (h *Handler) NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	return mux
}
