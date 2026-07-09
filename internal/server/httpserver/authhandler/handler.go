package authhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/authservice"

type Handler struct {
	authService authservice.Service
}

func New(authService authservice.Service) Handler {
	return Handler{authService: authService}
}
