package product

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
	"github.com/rojakkurniawan/concertic-product-service/internal/repo"
	"github.com/rojakkurniawan/concertic-product-service/internal/usecase"
)

// UseCase implements product operations.
type UseCase struct {
	products repo.ProductRepo
}

// New creates a product use case.
func New(products repo.ProductRepo) usecase.Product {
	return &UseCase{products: products}
}

// Create validates and persists a new draft product owned by an organizer.
func (uc *UseCase) Create(ctx context.Context, organizerID, title, description, venue string, startsAt time.Time) (entity.Product, error) {
	organizerID = strings.TrimSpace(organizerID)
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	venue = strings.TrimSpace(venue)

	if organizerID == "" {
		return entity.Product{}, entity.InvalidRequest("organizer ID is required")
	}
	if title == "" {
		return entity.Product{}, entity.InvalidRequest("title is required")
	}
	if venue == "" {
		return entity.Product{}, entity.InvalidRequest("venue is required")
	}
	if !startsAt.After(time.Now()) {
		return entity.Product{}, entity.InvalidRequest("starts_at must be in the future")
	}

	now := time.Now().UTC()
	product := entity.Product{
		ID:          uuid.New().String(),
		OrganizerID: organizerID,
		Title:       title,
		Description: description,
		Venue:       venue,
		StartsAt:    startsAt.UTC(),
		Status:      entity.ProductStatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.products.Store(ctx, &product); err != nil {
		return entity.Product{}, fmt.Errorf("product.UseCase.Create: uc.products.Store: %w", err)
	}

	return product, nil
}

// GetByID returns a product by ID.
func (uc *UseCase) GetByID(ctx context.Context, productID string) (entity.Product, error) {
	product, err := uc.products.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, entity.ErrProductNotFound) {
			return entity.Product{}, entity.ErrProductNotFound
		}

		return entity.Product{}, fmt.Errorf("product.UseCase.GetByID: uc.products.GetByID: %w", err)
	}

	return product, nil
}
