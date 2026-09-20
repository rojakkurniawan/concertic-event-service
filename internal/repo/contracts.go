package repo

import (
	"context"

	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
)

type (
	ProductRepo interface {
		Store(ctx context.Context, product *entity.Product) error
		GetByID(ctx context.Context, id string) (entity.Product, error)
	}

	SessionRepo interface {
		IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
	}
)
