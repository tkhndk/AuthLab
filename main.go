package main

import (
	"AuthLab/internal/handler"
	"AuthLab/internal/repository"
	"AuthLab/internal/service"
	"log"
	"net/http"
)

func main() {
	repo := repository.NewRepository()
	srv := service.NewService(repo)
	h := handler.NewHandler(srv)
	router := h.NewRouter()

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: router,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Error: ", err)
	}
}
