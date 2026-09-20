package entity

import "time"

// ProductStatus represents the publication state of a product.
type ProductStatus string

const (
	// ProductStatusDraft identifies a product that is not yet publicly visible.
	ProductStatusDraft ProductStatus = "draft"

	// ProductStatusPublished identifies a product that is publicly visible.
	ProductStatusPublished ProductStatus = "published"

	// ProductStatusCancelled identifies a product that is no longer available.
	ProductStatusCancelled ProductStatus = "cancelled"
)

// Product represents a concert event offered by an organizer.
type Product struct {
	ID          string        `json:"id"           examples:"550e8400-e29b-41d4-a716-446655440000"`
	OrganizerID string        `json:"organizer_id" examples:"550e8400-e29b-41d4-a716-446655440000"`
	Title       string        `json:"title"        examples:"Summer Night Live"`
	Description string        `json:"description"  examples:"An outdoor concert in Jakarta."`
	Venue       string        `json:"venue"        examples:"Istora Senayan"`
	StartsAt    time.Time     `json:"starts_at"    examples:"2026-07-01T12:00:00Z"`
	Status      ProductStatus `json:"status"       examples:"published"`
	CreatedAt   time.Time     `json:"created_at"   examples:"2026-01-01T00:00:00Z"`
	UpdatedAt   time.Time     `json:"updated_at"   examples:"2026-01-01T00:00:00Z"`
} // @name entity.Product
