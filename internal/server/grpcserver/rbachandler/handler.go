package rbachandler

import (
	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"github.com/khosrotabar/go-rbac-api/internal/service/authorizationservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/authservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/identityservice"
)

type Handler struct {
	rbacv1.UnimplementedRBACServiceServer

	authorizationService authorizationservice.Service
	identityService      identityservice.Service
	authService          authservice.Service
}

func New(
	authorizationService authorizationservice.Service,
	identityService identityservice.Service,
	authService authservice.Service,
) Handler {
	return Handler{
		authorizationService: authorizationService,
		identityService:      identityService,
		authService:          authService,
	}
}
