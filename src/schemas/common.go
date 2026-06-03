package schemas

type CommonResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PaginationParams struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

type PaginationResponse struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type ListRequest struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
	SortBy   string `form:"sort_by" json:"sort_by"`
	Order    string `form:"order" json:"order"`
	Search   string `form:"search" json:"search"`
}

type IDRequest struct {
	ID uint `uri:"id" json:"id" binding:"required"`
}

type BatchDeleteRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

type DateRangeRequest struct {
	StartDate string `form:"start_date" json:"start_date" binding:"required"`
	EndDate   string `form:"end_date" json:"end_date" binding:"required"`
}

type BulkCreateRequest struct {
	Items []interface{} `json:"items" binding:"required"`
}

type BulkUpdateRequest struct {
	Items []interface{} `json:"items" binding:"required"`
}

type ExportRequest struct {
	Format string `form:"format" json:"format"`
	Type   string `form:"type" json:"type"`
	IDs    []uint `form:"ids" json:"ids"`
}

type ImportRequest struct {
	Format string      `json:"format" binding:"required"`
	Data   interface{} `json:"data" binding:"required"`
}

type HealthResponse struct {
	Status   string            `json:"status"`
	Version  string            `json:"version"`
	Uptime   int64             `json:"uptime"`
	Database DatabaseHealth    `json:"database"`
}

type DatabaseHealth struct {
	Status   string `json:"status"`
	Driver   string `json:"driver"`
	Database string `json:"database"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type DeleteResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	ID      uint   `json:"id"`
}

type OperationResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Affected  int         `json:"affected"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}
