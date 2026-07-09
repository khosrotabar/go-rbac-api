package pgsqlpermission

type PermissionFilter struct {
	Search   string
	Service  string
	Resource string
	Action   string
	IsActive *bool
	IsSystem *bool
	Limit    int
	Offset   int
}
