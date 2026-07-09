package pgsqluser

type UserFilter struct {
	Search   string
	Email    string
	Username string
	IsActive *bool
	Limit    int
	Offset   int
}
