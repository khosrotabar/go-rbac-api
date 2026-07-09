package userhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/userservice"

type Handler struct {
	userService userservice.Service
}

func New(userService userservice.Service) Handler {
	return Handler{userService: userService}
}
