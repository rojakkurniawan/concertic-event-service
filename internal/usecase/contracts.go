// Package usecase defines contracts for application business logic.
package usecase

import (
	"context"
	"time"

	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
)

type (
	// Product defines business operations for product retrieval.
	Product interface {
		Create(ctx context.Context, organizerID, title, description, venue string, startsAt time.Time) (entity.Product, error)
		GetByID(ctx context.Context, productID string) (entity.Product, error)
	}
)
