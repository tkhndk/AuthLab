package handler

import "AuthLab/internal/service"

type Handler struct {
	service *service.Service
}

func NewService(service *service.Service) *Handler {
	return &Handler{
		service: service,
	}
}
