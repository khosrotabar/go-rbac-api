package server

import (
	"fmt"

	"github.com/khosrotabar/go-rbac-api/config"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlauthsession"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlpermission"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlrole"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlrolepermission"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlserviceclient"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqluser"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqluserrole"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/psgsqlaudit"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/authorizationservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/authservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/identityservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/permissionservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/rolepermissionservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/roleservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceclientservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/userroleservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/userservice"
	"gorm.io/gorm"
)

type Dependencies struct {
	Repositories Repositories
	Services     Services
}

type Repositories struct {
	User           *pgsqluser.DB
	Role           *pgsqlrole.DB
	Permission     *pgsqlpermission.DB
	UserRole       *pgsqluserrole.DB
	RolePermission *pgsqlrolepermission.DB
	ServiceClient  *pgsqlserviceclient.DB
	AuthSession    *pgsqlauthsession.DB
	Audit          *pgsqlaudit.DB
}

type Services struct {
	User           userservice.Service
	Role           roleservice.Service
	Permission     permissionservice.Service
	UserRole       userroleservice.Service
	RolePermission rolepermissionservice.Service
	Authorization  authorizationservice.Service
	Identity       identityservice.Service
	ServiceClient  serviceclientservice.Service
	Auth           authservice.Service
	Audit          auditservice.Service
}

func SetupService(cfg config.Config) (Dependencies, error) {
	db, err := psgsql.NewDB(cfg.Postgres)
	if err != nil {
		return Dependencies{}, fmt.Errorf("open postgres db: %w", err)
	}

	repos := SetupRepositories(db)
	services := SetupServices(repos, cfg)

	return Dependencies{
		Repositories: repos,
		Services:     services,
	}, nil
}

func SetupRepositories(db *gorm.DB) Repositories {
	return Repositories{
		User:           pgsqluser.New(db),
		Role:           pgsqlrole.New(db),
		Permission:     pgsqlpermission.New(db),
		UserRole:       pgsqluserrole.New(db),
		RolePermission: pgsqlrolepermission.New(db),
		ServiceClient:  pgsqlserviceclient.New(db),
		AuthSession:    pgsqlauthsession.New(db),
		Audit:          pgsqlaudit.New(db),
	}
}

func SetupServices(repos Repositories, cfg config.Config) Services {
	_ = cfg

	auditService := auditservice.New(repos.Audit)
	userService := userservice.New(repos.User, auditService)
	identityService := identityservice.New(repos.User, auditService)
	serviceClientService := serviceclientservice.New(repos.ServiceClient, auditService)
	authService := authservice.New(
		repos.User,
		repos.AuthSession,
		auditService,
		cfg.Auth.JWTSecret,
		cfg.Auth.Issuer,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
	)
	roleService := roleservice.New(repos.Role, auditService)
	permissionService := permissionservice.New(repos.Permission, auditService)
	userRoleService := userroleservice.New(
		repos.UserRole,
		repos.User,
		repos.Role,
		auditService,
	)
	rolePermissionService := rolepermissionservice.New(
		repos.RolePermission,
		repos.Role,
		repos.Permission,
		auditService,
	)
	authorizationService := authorizationservice.New(
		repos.User,
		repos.UserRole,
		repos.Role,
		repos.RolePermission,
		repos.Permission,
		auditService,
	)

	return Services{
		User:           userService,
		Role:           roleService,
		Permission:     permissionService,
		UserRole:       userRoleService,
		RolePermission: rolePermissionService,
		Authorization:  authorizationService,
		Identity:       identityService,
		ServiceClient:  serviceClientService,
		Auth:           authService,
		Audit:          auditService,
	}
}
