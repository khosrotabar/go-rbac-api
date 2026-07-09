package pgsqlrole

type RoleFilter struct {
	Search   string
	Service  string
	IsActive *bool
	IsSystem *bool
	Limit    int
	Offset   int
}
