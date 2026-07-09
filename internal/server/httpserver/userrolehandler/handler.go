package userrolehandler

import "github.com/khosrotabar/go-rbac-api/internal/service/userroleservice"

type Handler struct {
	userRoleService userroleservice.Service
}

func New(userRoleService userroleservice.Service) Handler {
	return Handler{userRoleService: userRoleService}
}
