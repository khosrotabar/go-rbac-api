package serviceclienthandler

import "github.com/khosrotabar/go-rbac-api/internal/service/serviceclientservice"

type Handler struct {
	serviceClientService serviceclientservice.Service
}

func New(serviceClientService serviceclientservice.Service) Handler {
	return Handler{serviceClientService: serviceClientService}
}
