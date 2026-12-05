package handler

import "net/http"

func (h *Handler) NewRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", h.Health)

	// Authentication
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.Logout)
	mux.HandleFunc("POST /refresh", h.Refresh)

	// User
	mux.HandleFunc("GET /me", h.GetMe)

	// Notes
	mux.HandleFunc("GET /notes", h.GetNotes)
	mux.HandleFunc("POST /notes", h.CreateNotes)
	mux.HandleFunc("GET /notes/{id}", h.GetNote)
	mux.HandleFunc("DELETE /notes/{id}", h.DeleteNote)

	// Administration
	mux.HandleFunc("GET /admin/users", h.GetUsers)

	return mux
}
