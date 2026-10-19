package event

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/pkg/postgres"
)

// Repo implements event persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates an event repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.EventRepo {
	return &Repo{pg}
}

// Store persists a new event.
func (r *Repo) Store(ctx context.Context, event *entity.Event) error {
	query, args, err := r.Builder.Insert("events").
		Columns("id", "organizer_id", "title", "description", "banner_url", "venue", "city", "province", "starts_at", "ends_at", "status", "created_at", "updated_at").
		Values(event.ID, event.OrganizerID, event.Title, event.Description, event.BannerURL, event.Venue, event.City, event.Province, event.StartsAt, event.EndsAt, event.Status, event.CreatedAt, event.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("event.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	if _, err := r.Pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("event.Repo.Store: r.Pool.Exec: %w", err)
	}

	return nil
}

// GetByID returns an event by ID, excluding archived rows.
func (r *Repo) GetByID(ctx context.Context, id string) (entity.Event, error) {
	query, args, err := r.Builder.Select("id", "organizer_id", "title", "description", "banner_url", "venue", "city", "province", "starts_at", "ends_at", "status", "created_at", "updated_at").
		From("events").
		Where(sq.Eq{"id": id}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return entity.Event{}, fmt.Errorf("event.Repo.GetByID: r.Builder.Select.ToSql: %w", err)
	}

	var event entity.Event

	err = r.Pool.QueryRow(ctx, query, args...).Scan(
		&event.ID,
		&event.OrganizerID,
		&event.Title,
		&event.Description,
		&event.BannerURL,
		&event.Venue,
		&event.City,
		&event.Province,
		&event.StartsAt,
		&event.EndsAt,
		&event.Status,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.Repo.GetByID: r.Pool.QueryRow.Scan: %w", err)
	}

	return event, nil
}

// List returns a paginated set of events filtered by the given query.
func (r *Repo) List(ctx context.Context, query repo.EventListQuery) ([]entity.Event, int64, error) {
	filters := sq.And{sq.Expr("deleted_at IS NULL")}

	if query.OrganizerID != "" {
		filters = append(filters, sq.Eq{"organizer_id": query.OrganizerID})
	}

	if query.Status != "" {
		filters = append(filters, sq.Eq{"status": query.Status})
	}

	if query.Search != "" {
		pattern := "%" + query.Search + "%"
		filters = append(filters, sq.Or{
			sq.ILike{"title": pattern},
			sq.ILike{"venue": pattern},
			sq.ILike{"city": pattern},
		})
	}

	if query.City != "" {
		filters = append(filters, sq.ILike{"city": query.City})
	}

	countQuery, countArgs, err := r.Builder.Select("COUNT(*)").From("events").Where(filters).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("event.Repo.List: countBuilder.ToSql: %w", err)
	}

	var total int64
	if err := r.Pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("event.Repo.List: r.Pool.QueryRow.Scan: %w", err)
	}

	orderBy := "created_at DESC"
	if query.UpcomingFirst {
		orderBy = "starts_at ASC"
	}

	listQuery, listArgs, err := r.Builder.Select("id", "organizer_id", "title", "description", "banner_url", "venue", "city", "province", "starts_at", "ends_at", "status", "created_at", "updated_at").
		From("events").
		Where(filters).
		OrderBy(orderBy).
		Limit(query.Limit).
		Offset(query.Offset).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("event.Repo.List: listBuilder.ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("event.Repo.List: r.Pool.Query: %w", err)
	}
	defer rows.Close()

	events := make([]entity.Event, 0)

	for rows.Next() {
		var event entity.Event

		if err := rows.Scan(
			&event.ID,
			&event.OrganizerID,
			&event.Title,
			&event.Description,
			&event.BannerURL,
			&event.Venue,
			&event.City,
			&event.Province,
			&event.StartsAt,
			&event.EndsAt,
			&event.Status,
			&event.CreatedAt,
			&event.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("event.Repo.List: rows.Scan: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("event.Repo.List: rows.Err: %w", err)
	}

	return events, total, nil
}

// Update persists the current event fields.
func (r *Repo) Update(ctx context.Context, event *entity.Event) error {
	query, args, err := r.Builder.Update("events").
		Set("title", event.Title).
		Set("description", event.Description).
		Set("banner_url", event.BannerURL).
		Set("venue", event.Venue).
		Set("city", event.City).
		Set("province", event.Province).
		Set("starts_at", event.StartsAt).
		Set("ends_at", event.EndsAt).
		Set("status", event.Status).
		Set("updated_at", event.UpdatedAt).
		Where(sq.Eq{"id": event.ID}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("event.Repo.Update: r.Builder.Update.ToSql: %w", err)
	}

	result, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("event.Repo.Update: r.Pool.Exec: %w", err)
	}

	if result.RowsAffected() == 0 {
		return entity.ErrEventNotFound
	}

	return nil
}

// SoftDelete archives an event without removing the row.
func (r *Repo) SoftDelete(ctx context.Context, id string, at time.Time) error {
	query, args, err := r.Builder.Update("events").
		Set("deleted_at", at).
		Set("updated_at", at).
		Where(sq.Eq{"id": id}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("event.Repo.SoftDelete: r.Builder.Update.ToSql: %w", err)
	}

	result, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("event.Repo.SoftDelete: r.Pool.Exec: %w", err)
	}

	if result.RowsAffected() == 0 {
		return entity.ErrEventNotFound
	}

	return nil
}
