package authorizationhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/authorizationservice"

type Handler struct {
	authorizationService authorizationservice.Service
}

func New(authorizationService authorizationservice.Service) Handler {
	return Handler{authorizationService: authorizationService}
}
