package base

type Request struct {
	UserID string `schema:"userId" binding:"required"`
}

type ResponseData struct {
	ErrorCode    string      `json:"errCode"`
	ErrorMessage string      `json:"errMsg"`
	Success      bool        `json:"success"`
	Data         interface{} `json:"data"`
}

type PagingRequest struct {
	PageNumber int
	PageSize   int
}
