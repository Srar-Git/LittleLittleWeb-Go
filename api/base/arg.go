package base

type ResponseData struct {
	ErrorCode    string `json:"errCode"`
	ErrorMessage string `json:"errMsg"`
	Success      bool   `json:"success"`
}

type PagingRequest struct {
	PageNumber int
	PageSize   int
}
