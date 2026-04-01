package utils

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// PaginationResponse represents a paginated response
type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"totalPages"`
	HasNext    bool        `json:"hasNext"`
	HasPrev    bool        `json:"hasPrev"`
}

// NewPaginationParams creates pagination params with defaults
func NewPaginationParams(page, pageSize int) PaginationParams {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // Max page size
	}
	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
	}
}

// CalculateOffset calculates the offset for database queries
func (p PaginationParams) CalculateOffset() int {
	return (p.Page - 1) * p.PageSize
}

// CalculateTotalPages calculates total pages from total items
func CalculateTotalPages(total int64, pageSize int) int {
	if total == 0 || pageSize == 0 {
		return 0
	}
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}

// NewPaginationResponse creates a pagination response
func NewPaginationResponse(data interface{}, total int64, params PaginationParams) PaginationResponse {
	totalPages := CalculateTotalPages(total, params.PageSize)
	return PaginationResponse{
		Data:       data,
		Page:       params.Page,
		PageSize:   params.PageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    params.Page < totalPages,
		HasPrev:    params.Page > 1,
	}
}

// Pagination creates a pagination response with page and pageSize
func Pagination(data interface{}, total int64, page, pageSize int) PaginationResponse {
	params := NewPaginationParams(page, pageSize)
	return NewPaginationResponse(data, total, params)
}
