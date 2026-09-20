package request

import "time"

// CreateProduct contains fields required to create a concert product.
type CreateProduct struct {
	Title       string    `json:"title"       binding:"required,min=2,max=200" examples:"Summer Night Live"`
	Description string    `json:"description" binding:"max=5000"              examples:"An outdoor concert in Jakarta."`
	Venue       string    `json:"venue"       binding:"required,min=2,max=200" examples:"Istora Senayan"`
	StartsAt    time.Time `json:"starts_at"   binding:"required"              examples:"2026-10-01T12:00:00Z"`
} // @name v1.CreateProduct
