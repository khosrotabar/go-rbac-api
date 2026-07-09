package audithandler

import "github.com/khosrotabar/go-rbac-api/internal/service/auditservice"

type Handler struct {
	auditService auditservice.Service
}

func New(auditService auditservice.Service) Handler {
	return Handler{auditService: auditService}
}
