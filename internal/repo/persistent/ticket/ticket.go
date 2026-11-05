package ticket

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/pkg/postgres"
	"github.com/shopspring/decimal"
)

const ticketColumns = "id, event_id, category, name, price, stock, status, is_bundle, bundle_amount, max_per_transaction, valid_on, sale_starts_at, sale_ends_at, created_at, updated_at"

// Repo implements ticket persistence using PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates a ticket repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.TicketRepo {
	return &Repo{pg}
}

// Store persists a new ticket.
func (r *Repo) Store(ctx context.Context, ticket *entity.Ticket) error {
	query, args, err := r.Builder.Insert("tickets").
		Columns("id", "event_id", "category", "name", "price", "stock", "status", "is_bundle", "bundle_amount", "max_per_transaction", "valid_on", "sale_starts_at", "sale_ends_at", "created_at", "updated_at").
		Values(ticket.ID, ticket.EventID, ticket.Category, ticket.Name, decimalToNumeric(ticket.Price), ticket.Stock, storedStatus(ticket.Status), ticket.IsBundle, ticket.BundleAmount, ticket.MaxPerTransaction, ticket.ValidOn, ticket.SaleStartsAt, ticket.SaleEndsAt, ticket.CreatedAt, ticket.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("ticket.Repo.Store: r.Builder.Insert.ToSql: %w", err)
	}

	if _, err := r.Pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("ticket.Repo.Store: r.Pool.Exec: %w", err)
	}

	return nil
}

// GetByID returns a ticket by ID, excluding archived rows.
func (r *Repo) GetByID(ctx context.Context, id string) (entity.Ticket, error) {
	query, args, err := r.Builder.Select(ticketColumns).
		From("tickets").
		Where(sq.Eq{"id": id}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return entity.Ticket{}, fmt.Errorf("ticket.Repo.GetByID: r.Builder.Select.ToSql: %w", err)
	}

	ticket, err := scanTicket(r.Pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Ticket{}, entity.ErrTicketNotFound
		}

		return entity.Ticket{}, fmt.Errorf("ticket.Repo.GetByID: scanTicket: %w", err)
	}

	return ticket, nil
}

// List returns a paginated set of tickets for one event.
func (r *Repo) List(ctx context.Context, query repo.TicketListQuery) ([]entity.Ticket, int64, error) {
	if query.EventID == "" {
		return nil, 0, fmt.Errorf("ticket.Repo.List: event ID is required")
	}

	filters := sq.And{
		sq.Expr("deleted_at IS NULL"),
		sq.Eq{"event_id": query.EventID},
	}

	if query.Status != "" {
		filters = append(filters, statusFilter(query))
	}

	if query.Search != "" {
		pattern := "%" + query.Search + "%"
		filters = append(filters, sq.Or{
			sq.ILike{"name": pattern},
			sq.ILike{"category": pattern},
		})
	}

	countQuery, countArgs, err := r.Builder.Select("COUNT(*)").From("tickets").Where(filters).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("ticket.Repo.List: countBuilder.ToSql: %w", err)
	}

	var total int64
	if err := r.Pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("ticket.Repo.List: r.Pool.QueryRow.Scan: %w", err)
	}

	listQuery, listArgs, err := r.Builder.Select(ticketColumns).
		From("tickets").
		Where(filters).
		OrderBy("created_at ASC", "id ASC").
		Limit(query.Limit).
		Offset(query.Offset).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("ticket.Repo.List: listBuilder.ToSql: %w", err)
	}

	rows, err := r.Pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("ticket.Repo.List: r.Pool.Query: %w", err)
	}
	defer rows.Close()

	tickets := make([]entity.Ticket, 0)

	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("ticket.Repo.List: scanTicket: %w", err)
		}

		tickets = append(tickets, ticket)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("ticket.Repo.List: rows.Err: %w", err)
	}

	return tickets, total, nil
}

// Update persists the current ticket fields.
func (r *Repo) Update(ctx context.Context, ticket *entity.Ticket) error {
	query, args, err := r.Builder.Update("tickets").
		Set("category", ticket.Category).
		Set("name", ticket.Name).
		Set("price", decimalToNumeric(ticket.Price)).
		Set("stock", ticket.Stock).
		Set("status", storedStatus(ticket.Status)).
		Set("is_bundle", ticket.IsBundle).
		Set("bundle_amount", ticket.BundleAmount).
		Set("max_per_transaction", ticket.MaxPerTransaction).
		Set("valid_on", ticket.ValidOn).
		Set("sale_starts_at", ticket.SaleStartsAt).
		Set("sale_ends_at", ticket.SaleEndsAt).
		Set("updated_at", ticket.UpdatedAt).
		Where(sq.Eq{"id": ticket.ID}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("ticket.Repo.Update: r.Builder.Update.ToSql: %w", err)
	}

	result, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("ticket.Repo.Update: r.Pool.Exec: %w", err)
	}

	if result.RowsAffected() == 0 {
		return entity.ErrTicketNotFound
	}

	return nil
}

// SoftDelete archives a ticket without removing the row.
func (r *Repo) SoftDelete(ctx context.Context, id string, at time.Time) error {
	query, args, err := r.Builder.Update("tickets").
		Set("deleted_at", at).
		Set("updated_at", at).
		Where(sq.Eq{"id": id}).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("ticket.Repo.SoftDelete: r.Builder.Update.ToSql: %w", err)
	}

	result, err := r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("ticket.Repo.SoftDelete: r.Pool.Exec: %w", err)
	}

	if result.RowsAffected() == 0 {
		return entity.ErrTicketNotFound
	}

	return nil
}

// EndByEventID closes every active ticket sale for an event.
func (r *Repo) EndByEventID(ctx context.Context, eventID string, at time.Time) error {
	query, args, err := r.Builder.Update("tickets").
		Set("status", entity.TicketStatusEnded).
		Set("updated_at", at).
		Where(sq.Eq{"event_id": eventID}).
		Where(sq.Expr("deleted_at IS NULL")).
		Where(sq.NotEq{"status": entity.TicketStatusEnded}).
		ToSql()
	if err != nil {
		return fmt.Errorf("ticket.Repo.EndByEventID: r.Builder.Update.ToSql: %w", err)
	}

	if _, err := r.Pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("ticket.Repo.EndByEventID: r.Pool.Exec: %w", err)
	}

	return nil
}

// PauseOnSaleByEventID holds every on-sale ticket for an event.
func (r *Repo) PauseOnSaleByEventID(ctx context.Context, eventID string, at time.Time) error {
	query, args, err := r.Builder.Update("tickets").
		Set("status", entity.TicketStatusPaused).
		Set("updated_at", at).
		Where(sq.Eq{"event_id": eventID}).
		Where(onSaleNow(at)).
		Where(sq.Expr("deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return fmt.Errorf("ticket.Repo.PauseOnSaleByEventID: r.Builder.Update.ToSql: %w", err)
	}

	if _, err := r.Pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("ticket.Repo.PauseOnSaleByEventID: r.Pool.Exec: %w", err)
	}

	return nil
}

// CountValidOnOutside reports how many active tickets are valid outside the inclusive date range.
func (r *Repo) CountValidOnOutside(ctx context.Context, eventID string, start, end time.Time) (int64, error) {
	query, args, err := r.Builder.Select("COUNT(*)").
		From("tickets").
		Where(sq.Eq{"event_id": eventID}).
		Where(sq.Expr("deleted_at IS NULL")).
		Where(sq.Expr("(valid_on AT TIME ZONE 'UTC')::date < ?::date OR (valid_on AT TIME ZONE 'UTC')::date > ?::date", start.UTC().Format(time.DateOnly), end.UTC().Format(time.DateOnly))).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("ticket.Repo.CountValidOnOutside: r.Builder.Select.ToSql: %w", err)
	}

	var total int64
	if err := r.Pool.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("ticket.Repo.CountValidOnOutside: r.Pool.QueryRow.Scan: %w", err)
	}

	return total, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTicket(row rowScanner) (entity.Ticket, error) {
	var (
		ticket   entity.Ticket
		price    pgtype.Numeric
		status   *string
	)

	err := row.Scan(
		&ticket.ID,
		&ticket.EventID,
		&ticket.Category,
		&ticket.Name,
		&price,
		&ticket.Stock,
		&status,
		&ticket.IsBundle,
		&ticket.BundleAmount,
		&ticket.MaxPerTransaction,
		&ticket.ValidOn,
		&ticket.SaleStartsAt,
		&ticket.SaleEndsAt,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)
	if err != nil {
		return entity.Ticket{}, err
	}

	if status != nil {
		ticket.Status = entity.TicketStatus(*status)
	}

	amount, err := numericToDecimal(price)
	if err != nil {
		return entity.Ticket{}, err
	}

	ticket.Price = amount
	ticket.ValidOn = ticket.ValidOn.UTC()

	return ticket, nil
}

func numericToDecimal(value pgtype.Numeric) (decimal.Decimal, error) {
	if !value.Valid || value.NaN || value.InfinityModifier != pgtype.Finite || value.Int == nil {
		return decimal.Decimal{}, fmt.Errorf("invalid ticket price")
	}

	return decimal.NewFromBigInt(value.Int, value.Exp), nil
}

func storedStatus(status entity.TicketStatus) any {
	if status == "" || status == entity.TicketStatusNotStarted || status == entity.TicketStatusOnSale || status == entity.TicketStatusSoldOut {
		return nil
	}

	return status
}

func statusFilter(query repo.TicketListQuery) sq.Sqlizer {
	if !query.EventPublished {
		return sq.Eq{"status": query.Status}
	}

	inWindow := sq.And{
		sq.Expr("status IS NULL"),
		sq.Gt{"stock": 0},
		sq.Or{sq.Expr("sale_starts_at IS NULL"), sq.LtOrEq{"sale_starts_at": query.Now}},
		sq.Or{sq.Expr("sale_ends_at IS NULL"), sq.Gt{"sale_ends_at": query.Now}},
	}
	endedBySchedule := sq.And{
		sq.Expr("status IS NULL"),
		sq.Expr("sale_ends_at IS NOT NULL"),
		sq.LtOrEq{"sale_ends_at": query.Now},
	}
	soldOutBySchedule := sq.And{
		sq.Expr("status IS NULL"),
		sq.LtOrEq{"stock": 0},
		sq.Or{sq.Expr("sale_starts_at IS NULL"), sq.LtOrEq{"sale_starts_at": query.Now}},
		sq.Or{sq.Expr("sale_ends_at IS NULL"), sq.Gt{"sale_ends_at": query.Now}},
	}

	switch query.Status {
	case entity.TicketStatusOnSale:
		return inWindow
	case entity.TicketStatusNotStarted:
		return sq.And{
			sq.Expr("status IS NULL"),
			sq.Expr("sale_starts_at IS NOT NULL"),
			sq.Gt{"sale_starts_at": query.Now},
			sq.Or{sq.Expr("sale_ends_at IS NULL"), sq.Gt{"sale_ends_at": query.Now}},
		}
	case entity.TicketStatusEnded:
		return sq.Or{sq.Eq{"status": entity.TicketStatusEnded}, endedBySchedule}
	case entity.TicketStatusSoldOut:
		return sq.Or{sq.Eq{"status": entity.TicketStatusSoldOut}, soldOutBySchedule}
	default:
		return sq.Eq{"status": query.Status}
	}
}

func onSaleNow(at time.Time) sq.Sqlizer {
	return sq.And{
		sq.Expr("status IS NULL"),
		sq.Gt{"stock": 0},
		sq.Or{sq.Expr("sale_starts_at IS NULL"), sq.LtOrEq{"sale_starts_at": at}},
		sq.Or{sq.Expr("sale_ends_at IS NULL"), sq.Gt{"sale_ends_at": at}},
	}
}

func decimalToNumeric(value decimal.Decimal) pgtype.Numeric {
	coefficient := new(big.Int).Set(value.Coefficient())

	return pgtype.Numeric{
		Int:              coefficient,
		Exp:              value.Exponent(),
		Valid:            true,
		InfinityModifier: pgtype.Finite,
	}
}
