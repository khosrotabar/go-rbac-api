package rolepermissionhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/rolepermissionservice"

type Handler struct {
	rolePermissionService rolepermissionservice.Service
}

func New(rolePermissionService rolepermissionservice.Service) Handler {
	return Handler{rolePermissionService: rolePermissionService}
}
