package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
)

// ProductResponse represents the standard success envelope for product data.
type ProductResponse struct {
	Data Product `json:"data"`
} // @name v1.ProductResponse

// Product contains the public product fields returned by the API.
type Product struct {
	ID          string    `json:"id"           examples:"550e8400-e29b-41d4-a716-446655440000"`
	OrganizerID string    `json:"organizer_id" examples:"550e8400-e29b-41d4-a716-446655440000"`
	Title       string    `json:"title"        examples:"Summer Night Live"`
	Description string    `json:"description"  examples:"An outdoor concert in Jakarta."`
	Venue       string    `json:"venue"        examples:"Istora Senayan"`
	StartsAt    time.Time `json:"starts_at"    examples:"2026-07-01T12:00:00Z"`
	Status      string    `json:"status"       examples:"published"`
	CreatedAt   time.Time `json:"created_at"   examples:"2026-01-01T00:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at"   examples:"2026-01-01T00:00:00Z"`
} // @name v1.Product

// NewProductResponse converts a product entity into an API response using UTC timestamps.
func NewProductResponse(product entity.Product) ProductResponse {
	return ProductResponse{
		Data: Product{
			ID:          product.ID,
			OrganizerID: product.OrganizerID,
			Title:       product.Title,
			Description: product.Description,
			Venue:       product.Venue,
			StartsAt:    product.StartsAt.UTC(),
			Status:      string(product.Status),
			CreatedAt:   product.CreatedAt.UTC(),
			UpdatedAt:   product.UpdatedAt.UTC(),
		},
	}
}
