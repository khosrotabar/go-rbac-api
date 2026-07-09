package param

type PaginationRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
