package pgsqlserviceclient

type ServiceClientFilter struct {
	Search   string
	IsActive *bool
	Limit    int
	Offset   int
}
