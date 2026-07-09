package seed

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/pkg/apikey"
	"github.com/khosrotabar/go-rbac-api/pkg/password"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var seedMetadata = datatypes.JSON([]byte(`{"source":"seed"}`))

const (
	demoServiceClientName   = "billing-service"
	demoServiceClientAPIKey = "rbac_sk_demo_billing_service_key"
	demoAdminPassword       = "Admin@123456!"
	demoFinancePassword     = "Finance@123456!"
	demoViewerPassword      = "Viewer@123456!"
)

type roleSeed struct {
	Service     string
	Name        string
	DisplayName string
	Description string
	IsSystem    bool
}

type permissionSeed struct {
	Service     string
	Resource    string
	Action      string
	DisplayName string
	IsSystem    bool
}

func (s *Seeder) seedRBACDemo(ctx context.Context) (*Result, error) {
	result := &Result{DemoUsers: make(map[string]string)}

	users, err := s.seedUsers(ctx, result)
	if err != nil {
		return nil, err
	}

	roles, err := s.seedRoles(ctx, result)
	if err != nil {
		return nil, err
	}

	permissions, err := s.seedPermissions(ctx, result)
	if err != nil {
		return nil, err
	}

	if err := s.seedUserRoles(ctx, result, users, roles); err != nil {
		return nil, err
	}

	if err := s.seedRolePermissions(ctx, result, users["admin@example.com"].ID, roles, permissions); err != nil {
		return nil, err
	}

	if err := s.seedServiceClients(ctx, result); err != nil {
		return nil, err
	}

	for email, user := range users {
		result.DemoUsers[email] = user.ID.String()
	}

	return result, nil
}

func (s *Seeder) seedUsers(ctx context.Context, result *Result) (map[string]*model.User, error) {
	adminPasswordHash, err := password.Hash(demoAdminPassword)
	if err != nil {
		return nil, err
	}
	financePasswordHash, err := password.Hash(demoFinancePassword)
	if err != nil {
		return nil, err
	}
	viewerPasswordHash, err := password.Hash(demoViewerPassword)
	if err != nil {
		return nil, err
	}

	userSeeds := []*model.User{
		{
			Email:            "admin@example.com",
			Username:         "admin",
			PasswordHash:     stringPointer(adminPasswordHash),
			IdentityProvider: "local",
			ExternalSubject:  stringPointer("demo-admin-sub"),
			FirstName:        "Admin",
			LastName:         "User",
			IsActive:         true,
			IsVerified:       true,
		},
		{
			Email:            "finance@example.com",
			Username:         "finance",
			PasswordHash:     stringPointer(financePasswordHash),
			IdentityProvider: "local",
			ExternalSubject:  stringPointer("demo-finance-sub"),
			FirstName:        "Finance",
			LastName:         "Manager",
			IsActive:         true,
			IsVerified:       true,
		},
		{
			Email:            "viewer@example.com",
			Username:         "viewer",
			PasswordHash:     stringPointer(viewerPasswordHash),
			IdentityProvider: "local",
			ExternalSubject:  stringPointer("demo-viewer-sub"),
			FirstName:        "Viewer",
			LastName:         "User",
			IsActive:         true,
			IsVerified:       true,
		},
	}

	users := make(map[string]*model.User, len(userSeeds))
	for _, user := range userSeeds {
		created, err := s.ensureUser(ctx, user)
		if err != nil {
			return nil, err
		}
		addCount(&result.Users, created)
		users[user.Email] = user
	}

	return users, nil
}

func (s *Seeder) seedRoles(ctx context.Context, result *Result) (map[string]*model.Role, error) {
	roleSeeds := []roleSeed{
		{Service: "global", Name: "super_admin", DisplayName: "Super Admin", Description: "Full access across all services", IsSystem: true},
		{Service: "billing", Name: "admin", DisplayName: "Billing Admin", Description: "Full access to billing service", IsSystem: true},
		{Service: "billing", Name: "finance_manager", DisplayName: "Finance Manager", Description: "Can read and approve invoices"},
		{Service: "billing", Name: "viewer", DisplayName: "Billing Viewer", Description: "Can only read invoices"},
		{Service: "inventory", Name: "admin", DisplayName: "Inventory Admin", Description: "Full access to inventory service", IsSystem: true},
	}

	roles := make(map[string]*model.Role, len(roleSeeds))
	for _, seed := range roleSeeds {
		role := &model.Role{
			Service:     seed.Service,
			Name:        seed.Name,
			DisplayName: seed.DisplayName,
			Description: seed.Description,
			IsSystem:    seed.IsSystem,
			IsActive:    true,
		}

		created, err := s.ensureRole(ctx, role)
		if err != nil {
			return nil, err
		}
		addCount(&result.Roles, created)
		roles[roleKey(role.Service, role.Name)] = role
	}

	return roles, nil
}

func (s *Seeder) seedPermissions(ctx context.Context, result *Result) (map[string]*model.Permission, error) {
	permissionSeeds := []permissionSeed{
		{Service: "billing", Resource: "invoices", Action: "read", DisplayName: "Read Invoices"},
		{Service: "billing", Resource: "invoices", Action: "create", DisplayName: "Create Invoices"},
		{Service: "billing", Resource: "invoices", Action: "approve", DisplayName: "Approve Invoices"},
		{Service: "billing", Resource: "invoices", Action: "delete", DisplayName: "Delete Invoices"},
		{Service: "inventory", Resource: "products", Action: "read", DisplayName: "Read Products"},
		{Service: "inventory", Resource: "products", Action: "create", DisplayName: "Create Products"},
		{Service: "inventory", Resource: "products", Action: "delete", DisplayName: "Delete Products"},
		{Service: "global", Resource: "admin", Action: "full_access", DisplayName: "Full Admin Access", IsSystem: true},
		{Service: "rbac", Resource: "users", Action: "read", DisplayName: "Read RBAC Users", IsSystem: true},
		{Service: "rbac", Resource: "users", Action: "create", DisplayName: "Create RBAC Users", IsSystem: true},
		{Service: "rbac", Resource: "users", Action: "update", DisplayName: "Update RBAC Users", IsSystem: true},
		{Service: "rbac", Resource: "users", Action: "delete", DisplayName: "Delete RBAC Users", IsSystem: true},
		{Service: "rbac", Resource: "roles", Action: "read", DisplayName: "Read RBAC Roles", IsSystem: true},
		{Service: "rbac", Resource: "roles", Action: "create", DisplayName: "Create RBAC Roles", IsSystem: true},
		{Service: "rbac", Resource: "roles", Action: "update", DisplayName: "Update RBAC Roles", IsSystem: true},
		{Service: "rbac", Resource: "roles", Action: "delete", DisplayName: "Delete RBAC Roles", IsSystem: true},
		{Service: "rbac", Resource: "permissions", Action: "read", DisplayName: "Read RBAC Permissions", IsSystem: true},
		{Service: "rbac", Resource: "permissions", Action: "create", DisplayName: "Create RBAC Permissions", IsSystem: true},
		{Service: "rbac", Resource: "permissions", Action: "update", DisplayName: "Update RBAC Permissions", IsSystem: true},
		{Service: "rbac", Resource: "permissions", Action: "delete", DisplayName: "Delete RBAC Permissions", IsSystem: true},
		{Service: "rbac", Resource: "user_roles", Action: "read", DisplayName: "Read RBAC User Roles", IsSystem: true},
		{Service: "rbac", Resource: "user_roles", Action: "assign", DisplayName: "Assign RBAC User Roles", IsSystem: true},
		{Service: "rbac", Resource: "user_roles", Action: "remove", DisplayName: "Remove RBAC User Roles", IsSystem: true},
		{Service: "rbac", Resource: "role_permissions", Action: "read", DisplayName: "Read RBAC Role Permissions", IsSystem: true},
		{Service: "rbac", Resource: "role_permissions", Action: "assign", DisplayName: "Assign RBAC Role Permissions", IsSystem: true},
		{Service: "rbac", Resource: "role_permissions", Action: "remove", DisplayName: "Remove RBAC Role Permissions", IsSystem: true},
		{Service: "rbac", Resource: "audit_logs", Action: "read", DisplayName: "Read RBAC Audit Logs", IsSystem: true},
		{Service: "rbac", Resource: "service_clients", Action: "read", DisplayName: "Read RBAC Service Clients", IsSystem: true},
		{Service: "rbac", Resource: "service_clients", Action: "create", DisplayName: "Create RBAC Service Clients", IsSystem: true},
		{Service: "rbac", Resource: "service_clients", Action: "delete", DisplayName: "Delete RBAC Service Clients", IsSystem: true},
	}

	permissions := make(map[string]*model.Permission, len(permissionSeeds))
	for _, seed := range permissionSeeds {
		permission := &model.Permission{
			Service:     seed.Service,
			Resource:    seed.Resource,
			Action:      seed.Action,
			Name:        permissionName(seed.Service, seed.Resource, seed.Action),
			DisplayName: seed.DisplayName,
			IsSystem:    seed.IsSystem,
			IsActive:    true,
		}

		created, err := s.ensurePermission(ctx, permission)
		if err != nil {
			return nil, err
		}
		addCount(&result.Permissions, created)
		permissions[permission.Name] = permission
	}

	return permissions, nil
}

func (s *Seeder) seedUserRoles(ctx context.Context, result *Result, users map[string]*model.User, roles map[string]*model.Role) error {
	adminID := users["admin@example.com"].ID
	assignments := []struct {
		Email   string
		RoleKey string
	}{
		{Email: "admin@example.com", RoleKey: "global.super_admin"},
		{Email: "admin@example.com", RoleKey: "billing.admin"},
		{Email: "admin@example.com", RoleKey: "inventory.admin"},
		{Email: "finance@example.com", RoleKey: "billing.finance_manager"},
		{Email: "viewer@example.com", RoleKey: "billing.viewer"},
	}

	for _, assignment := range assignments {
		created, err := s.ensureUserRole(ctx, users[assignment.Email].ID, roles[assignment.RoleKey].ID, &adminID)
		if err != nil {
			return err
		}
		addCount(&result.UserRoleAssignments, created)
	}

	return nil
}

func (s *Seeder) seedRolePermissions(ctx context.Context, result *Result, adminID uuid.UUID, roles map[string]*model.Role, permissions map[string]*model.Permission) error {
	billingPermissions := []string{
		"billing.invoices.read",
		"billing.invoices.create",
		"billing.invoices.approve",
		"billing.invoices.delete",
	}
	inventoryPermissions := []string{
		"inventory.products.read",
		"inventory.products.create",
		"inventory.products.delete",
	}

	assignments := map[string][]string{
		"global.super_admin":      append([]string{"global.admin.full_access"}, append(append(billingPermissions, inventoryPermissions...), rbacManagementPermissions()...)...),
		"billing.admin":           billingPermissions,
		"billing.finance_manager": {"billing.invoices.read", "billing.invoices.approve"},
		"billing.viewer":          {"billing.invoices.read"},
		"inventory.admin":         inventoryPermissions,
	}

	for roleKey, permissionNames := range assignments {
		role := roles[roleKey]
		for _, permissionName := range permissionNames {
			permission := permissions[permissionName]
			created, err := s.ensureRolePermission(ctx, role.ID, permission.ID, &adminID)
			if err != nil {
				return err
			}
			addCount(&result.RolePermissionAssignments, created)
		}
	}

	return nil
}

func (s *Seeder) seedServiceClients(ctx context.Context, result *Result) error {
	keyPrefix, err := apikey.Prefix(demoServiceClientAPIKey)
	if err != nil {
		return err
	}

	client := &model.ServiceClient{
		Name:        demoServiceClientName,
		DisplayName: "Billing Service",
		Description: "Demo trusted service client for calling RBAC authorize and identity sync",
		KeyPrefix:   keyPrefix,
		KeyHash:     apikey.Hash(demoServiceClientAPIKey),
		IsActive:    true,
		Metadata:    seedMetadata,
	}

	created, err := s.ensureServiceClient(ctx, client)
	if err != nil {
		return err
	}
	addCount(&result.ServiceClients, created)

	return nil
}

func (s *Seeder) ensureUser(ctx context.Context, user *model.User) (bool, error) {
	var existing model.User
	err := s.db.WithContext(ctx).Where("email = ?", user.Email).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(user).Error
	}
	if err != nil {
		return false, err
	}

	existing.Username = user.Username
	existing.PasswordHash = user.PasswordHash
	if existing.IdentityProvider == "" {
		existing.IdentityProvider = user.IdentityProvider
	}
	if existing.ExternalSubject == nil || *existing.ExternalSubject == "" {
		existing.ExternalSubject = user.ExternalSubject
	}
	existing.FirstName = user.FirstName
	existing.LastName = user.LastName
	existing.IsActive = user.IsActive
	existing.IsVerified = user.IsVerified
	if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return false, err
	}

	*user = existing
	return false, nil
}

func (s *Seeder) ensureRole(ctx context.Context, role *model.Role) (bool, error) {
	var existing model.Role
	err := s.db.WithContext(ctx).Where("service = ? AND name = ?", role.Service, role.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(role).Error
	}
	if err != nil {
		return false, err
	}

	existing.DisplayName = role.DisplayName
	existing.Description = role.Description
	existing.IsSystem = role.IsSystem
	existing.IsActive = true
	if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return false, err
	}

	*role = existing
	return false, nil
}

func (s *Seeder) ensurePermission(ctx context.Context, permission *model.Permission) (bool, error) {
	var existing model.Permission
	err := s.db.WithContext(ctx).
		Where("service = ? AND resource = ? AND action = ?", permission.Service, permission.Resource, permission.Action).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(permission).Error
	}
	if err != nil {
		return false, err
	}

	existing.Name = permission.Name
	existing.DisplayName = permission.DisplayName
	existing.Description = permission.Description
	existing.IsSystem = permission.IsSystem
	existing.IsActive = true
	if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return false, err
	}

	*permission = existing
	return false, nil
}

func (s *Seeder) ensureUserRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID, assignedBy *uuid.UUID) (bool, error) {
	var existing model.UserRole
	err := s.db.WithContext(ctx).Where("user_id = ? AND role_id = ?", userID, roleID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(&model.UserRole{
			UserID:     userID,
			RoleID:     roleID,
			IsActive:   true,
			AssignedBy: assignedBy,
			Metadata:   seedMetadata,
		}).Error
	}
	if err != nil {
		return false, err
	}

	existing.IsActive = true
	existing.AssignedBy = assignedBy
	existing.Metadata = seedMetadata
	return false, s.db.WithContext(ctx).Save(&existing).Error
}

func (s *Seeder) ensureRolePermission(ctx context.Context, roleID uuid.UUID, permissionID uuid.UUID, grantedBy *uuid.UUID) (bool, error) {
	var existing model.RolePermission
	err := s.db.WithContext(ctx).Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(&model.RolePermission{
			RoleID:       roleID,
			PermissionID: permissionID,
			IsActive:     true,
			GrantedBy:    grantedBy,
			Metadata:     seedMetadata,
		}).Error
	}
	if err != nil {
		return false, err
	}

	existing.IsActive = true
	existing.GrantedBy = grantedBy
	existing.Metadata = seedMetadata
	return false, s.db.WithContext(ctx).Save(&existing).Error
}

func (s *Seeder) ensureServiceClient(ctx context.Context, client *model.ServiceClient) (bool, error) {
	var existing model.ServiceClient
	err := s.db.WithContext(ctx).Where("name = ?", client.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, s.db.WithContext(ctx).Create(client).Error
	}
	if err != nil {
		return false, err
	}

	existing.DisplayName = client.DisplayName
	existing.Description = client.Description
	existing.IsActive = client.IsActive
	existing.Metadata = seedMetadata
	existing.KeyPrefix = client.KeyPrefix
	existing.KeyHash = client.KeyHash
	if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return false, err
	}

	*client = existing
	return false, nil
}

func addCount(count *Count, created bool) {
	if created {
		count.Created++
		return
	}

	count.Reused++
}

func stringPointer(value string) *string {
	return &value
}

func roleKey(service string, name string) string {
	return service + "." + name
}

func permissionName(service string, resource string, action string) string {
	return service + "." + resource + "." + action
}

func rbacManagementPermissions() []string {
	return []string{
		"rbac.users.read",
		"rbac.users.create",
		"rbac.users.update",
		"rbac.users.delete",
		"rbac.roles.read",
		"rbac.roles.create",
		"rbac.roles.update",
		"rbac.roles.delete",
		"rbac.permissions.read",
		"rbac.permissions.create",
		"rbac.permissions.update",
		"rbac.permissions.delete",
		"rbac.user_roles.read",
		"rbac.user_roles.assign",
		"rbac.user_roles.remove",
		"rbac.role_permissions.read",
		"rbac.role_permissions.assign",
		"rbac.role_permissions.remove",
		"rbac.audit_logs.read",
		"rbac.service_clients.read",
		"rbac.service_clients.create",
		"rbac.service_clients.delete",
	}
}
