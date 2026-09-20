package product

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
	"github.com/rojakkurniawan/concertic-product-service/internal/repo"
	"github.com/rojakkurniawan/concertic-product-service/pkg/postgres"
)

// Repo implements product persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates a product repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.ProductRepo {
	return &Repo{pg}
}

// Store persists a new product.
func (r *Repo) Store(ctx context.Context, product *entity.Product) error {
	query, args, err := r.Builder.Insert("products").
		Columns("id", "organizer_id", "title", "description", "venue", "starts_at", "status", "created_at", "updated_at").
		Values(product.ID, product.OrganizerID, product.Title, product.Description, product.Venue, product.StartsAt, product.Status, product.CreatedAt, product.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("product.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	if _, err := r.Pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("product.Repo.Store: r.Pool.Exec: %w", err)
	}

	return nil
}

// GetByID returns a product by ID, excluding archived rows.
func (r *Repo) GetByID(ctx context.Context, id string) (entity.Product, error) {
	query, args, err := r.Builder.Select("id", "organizer_id", "title", "description", "venue", "starts_at", "status", "created_at", "updated_at").
		From("products").
		Where(sq.Eq{"id": id, "deleted_at": nil}).
		ToSql()
	if err != nil {
		return entity.Product{}, fmt.Errorf("product.Repo.GetByID: r.Builder.Select.ToSql: %w", err)
	}

	product, err := r.scanProduct(ctx, query, args)
	if err != nil {
		return entity.Product{}, fmt.Errorf("product.Repo.GetByID: %w", err)
	}

	return product, nil
}

func (r *Repo) scanProduct(ctx context.Context, query string, args []any) (entity.Product, error) {
	var product entity.Product

	err := r.Pool.QueryRow(ctx, query, args...).Scan(
		&product.ID,
		&product.OrganizerID,
		&product.Title,
		&product.Description,
		&product.Venue,
		&product.StartsAt,
		&product.Status,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Product{}, entity.ErrProductNotFound
		}

		return entity.Product{}, fmt.Errorf("product.Repo.scanProduct: r.Pool.QueryRow.Scan: %w", err)
	}

	return product, nil
}
