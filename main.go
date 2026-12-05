package main

import (
	"log"
	"net/http"

	"github.com/tkhndk/AuthLab/internal/handler"
	"github.com/tkhndk/AuthLab/internal/repository"
	"github.com/tkhndk/AuthLab/internal/service"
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

	log.Printf("Gin сервер працює на http://localhost%s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Error: ", err)
	}
}
