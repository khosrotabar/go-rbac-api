package seed

import (
	"context"

	"gorm.io/gorm"
)

type Seeder struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Seeder {
	return &Seeder{db: db}
}

type Count struct {
	Created int
	Reused  int
}

type Result struct {
	Users                     Count
	Roles                     Count
	Permissions               Count
	ServiceClients            Count
	UserRoleAssignments       Count
	RolePermissionAssignments Count
	DemoUsers                 map[string]string
}

func (s *Seeder) SeedRBACDemo(ctx context.Context) (*Result, error) {
	return s.seedRBACDemo(ctx)
}
