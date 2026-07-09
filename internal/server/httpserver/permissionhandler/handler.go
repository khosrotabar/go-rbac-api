package permissionhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/permissionservice"

type Handler struct {
	permissionService permissionservice.Service
}

func New(permissionService permissionservice.Service) Handler {
	return Handler{permissionService: permissionService}
}
