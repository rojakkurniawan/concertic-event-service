package request

import "time"

// CreateEvent contains fields required to create a concert event.
type CreateEvent struct {
	Title       string     `json:"title"       binding:"required,min=2,max=200" examples:"Summer Night Live"`
	Description string     `json:"description" binding:"max=5000"              examples:"An outdoor concert in Jakarta."`
	BannerURL   *string    `json:"banner_url"  binding:"omitempty,url,max=2048" examples:"https://cdn.example/banner.jpg"`
	Venue       string     `json:"venue"       binding:"required,min=2,max=200" examples:"Istora Senayan"`
	City        *string    `json:"city"        binding:"omitempty,max=100"     examples:"Jakarta"`
	Province    *string    `json:"province"    binding:"omitempty,max=100"     examples:"DKI Jakarta"`
	StartsAt    time.Time  `json:"starts_at"   binding:"required"              examples:"2026-10-01T12:00:00Z"`
	EndsAt      *time.Time `json:"ends_at"                                    examples:"2026-10-01T16:00:00Z"`
} // @name v1.CreateEvent

// UpdateEvent contains optional event fields. At least one field must be provided.
type UpdateEvent struct {
	Title       *string    `json:"title"       binding:"omitempty,min=2,max=200" examples:"Summer Night Live"`
	Description *string    `json:"description" binding:"omitempty,max=5000"      examples:"An outdoor concert in Jakarta."`
	BannerURL   *string    `json:"banner_url"  binding:"omitempty,url,max=2048"  examples:"https://cdn.example/banner.jpg"`
	Venue       *string    `json:"venue"       binding:"omitempty,min=2,max=200" examples:"Istora Senayan"`
	City        *string    `json:"city"        binding:"omitempty,max=100"       examples:"Jakarta"`
	Province    *string    `json:"province"    binding:"omitempty,max=100"       examples:"DKI Jakarta"`
	StartsAt    *time.Time `json:"starts_at"                                    examples:"2026-10-01T12:00:00Z"`
	EndsAt      *time.Time `json:"ends_at"                                      examples:"2026-10-01T16:00:00Z"`
} // @name v1.UpdateEvent

// ListEvents contains optional filters for event collections.
type ListEvents struct {
	Page   int    `form:"page"   examples:"1"`
	Limit  int    `form:"limit"  examples:"20"`
	Search string `form:"search" examples:"summer"`
	City   string `form:"city"   examples:"Jakarta"`
	Status string `form:"status" examples:"draft"`
} // @name v1.ListEvents
