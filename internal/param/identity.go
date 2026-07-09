package param

type SyncIdentityRequest struct {
	IdentityProvider string `json:"identity_provider"`
	Subject          string `json:"subject"`
	Email            string `json:"email"`
	Username         string `json:"username"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	IsVerified       *bool  `json:"is_verified"`
}

type SyncIdentityResponse struct {
	User    UserResponse `json:"user"`
	Created bool         `json:"created"`
}
