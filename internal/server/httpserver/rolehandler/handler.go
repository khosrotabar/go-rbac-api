package rolehandler

import "github.com/khosrotabar/go-rbac-api/internal/service/roleservice"

type Handler struct {
	roleService roleservice.Service
}

func New(roleService roleservice.Service) Handler {
	return Handler{roleService: roleService}
}
