package request

import "time"

// CreateTicket contains fields required to create a ticket type.
type CreateTicket struct {
	Category          *string    `json:"category"            binding:"omitempty,max=100"      examples:"Regular"`
	Name              string     `json:"name"                binding:"required,min=2,max=255" examples:"Festival"`
	Price             string     `json:"price"               binding:"required"               examples:"250000"`
	Stock             int        `json:"stock"               binding:"gte=0"                  examples:"500"`
	IsBundle          bool       `json:"is_bundle"           examples:"false"`
	BundleAmount      *int       `json:"bundle_amount"       binding:"omitempty,gte=1"        examples:"2"`
	MaxPerTransaction *int       `json:"max_per_transaction" binding:"omitempty,gte=1"        examples:"4"`
	ValidOn           time.Time  `json:"valid_on"            binding:"required"               examples:"2026-11-20T00:00:00Z"`
	SaleStartsAt      *time.Time `json:"sale_starts_at"      examples:"2026-06-01T00:00:00Z"`
	SaleEndsAt        *time.Time `json:"sale_ends_at"        examples:"2026-07-01T11:00:00Z"`
} // @name v1.CreateTicket

// UpdateTicket contains optional ticket fields. At least one field must be provided.
type UpdateTicket struct {
	Category          *string    `json:"category"            binding:"omitempty,max=100"       examples:"Regular"`
	Name              *string    `json:"name"                binding:"omitempty,min=2,max=255" examples:"Festival"`
	Price             *string    `json:"price"               binding:"omitempty"               examples:"250000"`
	Stock             *int       `json:"stock"               binding:"omitempty,gte=0"         examples:"500"`
	IsBundle          *bool      `json:"is_bundle"           examples:"false"`
	BundleAmount      *int       `json:"bundle_amount"       binding:"omitempty,gte=1"         examples:"2"`
	MaxPerTransaction *int       `json:"max_per_transaction" binding:"omitempty,gte=1"         examples:"4"`
	ValidOn           *time.Time `json:"valid_on"            examples:"2026-11-20T00:00:00Z"`
	SaleStartsAt      *time.Time `json:"sale_starts_at"      examples:"2026-06-01T00:00:00Z"`
	SaleEndsAt        *time.Time `json:"sale_ends_at"        examples:"2026-07-01T11:00:00Z"`
} // @name v1.UpdateTicket

// ListTickets contains optional filters for ticket collections.
type ListTickets struct {
	Page   int    `form:"page"   examples:"1"`
	Limit  int    `form:"limit"  examples:"20"`
	Search string `form:"search" examples:"festival"`
	Status string `form:"status" examples:"on_sale"`
} // @name v1.ListTickets
