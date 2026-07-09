package identityhandler

import "github.com/khosrotabar/go-rbac-api/internal/service/identityservice"

type Handler struct {
	identityService identityservice.Service
}

func New(identityService identityservice.Service) Handler {
	return Handler{identityService: identityService}
}
