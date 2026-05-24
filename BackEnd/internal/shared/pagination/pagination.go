package pagination

import "geo-task-manager/internal/shared/constants"

// Params holds pagination input from HTTP or usecase layers.
type Params struct {
	Page  int
	Limit int
}

// Meta is returned in API success responses.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Normalize applies defaults and caps limit.
func (p *Params) Normalize() {
	if p.Page < 1 {
		p.Page = constants.DefaultPage
	}
	if p.Limit < 1 {
		p.Limit = constants.DefaultLimit
	}
	if p.Limit > constants.MaxLimit {
		p.Limit = constants.MaxLimit
	}
}

// NewMeta builds pagination metadata from total count.
func NewMeta(page, limit int, total int64) Meta {
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}
	if totalPages < 1 && total > 0 {
		totalPages = 1
	}
	return Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// Offset returns the skip value for database queries.
func (p *Params) Offset() int {
	return (p.Page - 1) * p.Limit
}
