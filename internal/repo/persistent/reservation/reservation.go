package reservation

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/pkg/postgres"
	"github.com/shopspring/decimal"
)

// Repo stores ticket reservations in PostgreSQL.
type Repo struct {
	*postgres.Postgres
}

// New creates a reservation repository backed by a PostgreSQL connection pool.
func New(pg *postgres.Postgres) repo.ReservationRepo {
	return &Repo{pg}
}

// Save locks one order, applies the use case decision, and commits that write.
func (r *Repo) Save(ctx context.Context, orderID string, decide func(repo.ReservationView) (repo.ReservationSave, error)) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("reservation.Repo.Save: r.Pool.Begin: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	existing, err := lockReservations(ctx, r.Builder, tx, orderID)
	if err != nil {
		return err
	}

	save, err := decide(repo.ReservationView{
		Existing: existing,
		Tickets: func(ids []string) (map[string]entity.ReservableTicket, error) {
			return lockTickets(ctx, r.Builder, tx, ids)
		},
	})
	if err != nil {
		return err
	}

	for _, item := range save.Inserts {
		if err := insertReservation(ctx, r.Builder, tx, orderID, item); err != nil {
			return err
		}
	}

	for _, stock := range save.Stocks {
		if err := writeStock(ctx, tx, stock); err != nil {
			return err
		}
	}

	for _, item := range save.Updates {
		if err := writeStatus(ctx, tx, item); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("reservation.Repo.Save: tx.Commit: %w", err)
	}

	return nil
}

func lockReservations(ctx context.Context, builder sq.StatementBuilderType, tx pgx.Tx, orderID string) ([]entity.ReservedItem, error) {
	query, args, err := builder.Select(
		"id",
		"ticket_id",
		"quantity",
		"price",
		"ticket_name",
		"event_name",
		"valid_on",
		"status",
		"created_at",
		"updated_at",
	).
		From("ticket_reservations").
		Where(sq.Eq{"order_id": orderID}).
		OrderBy("ticket_id ASC").
		Suffix("FOR UPDATE").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockReservations.ToSql: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockReservations.Query: %w", err)
	}
	defer rows.Close()

	items := make([]entity.ReservedItem, 0)

	for rows.Next() {
		var (
			item  entity.ReservedItem
			price pgtype.Numeric
		)

		if err := rows.Scan(
			&item.ID,
			&item.TicketID,
			&item.Quantity,
			&price,
			&item.TicketName,
			&item.EventName,
			&item.ValidOn,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("reservation.Repo.Save: lockReservations.Scan: %w", err)
		}

		amount, err := numericToDecimal(price)
		if err != nil {
			return nil, fmt.Errorf("reservation.Repo.Save: lockReservations.Price: %w", err)
		}

		item.Price = amount
		item.ValidOn = item.ValidOn.UTC()
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockReservations.Rows: %w", err)
	}

	return items, nil
}

func lockTickets(ctx context.Context, builder sq.StatementBuilderType, tx pgx.Tx, ids []string) (map[string]entity.ReservableTicket, error) {
	tickets := make(map[string]entity.ReservableTicket, len(ids))
	if len(ids) == 0 {
		return tickets, nil
	}

	query, args, err := builder.Select(
		"t.id",
		"t.name",
		"e.title",
		"t.price",
		"t.stock",
		"t.status",
		"t.max_per_transaction",
		"t.valid_on",
		"t.sale_starts_at",
		"t.sale_ends_at",
		"e.status",
	).
		From("tickets t").
		Join("events e ON e.id = t.event_id").
		Where(sq.Eq{"t.id": ids}).
		Where(sq.Expr("t.deleted_at IS NULL")).
		Where(sq.Expr("e.deleted_at IS NULL")).
		OrderBy("t.id ASC").
		Suffix("FOR UPDATE OF t").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockTickets.ToSql: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockTickets.Query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			ticket entity.ReservableTicket
			price  pgtype.Numeric
			status *string
		)

		if err := rows.Scan(
			&ticket.ID,
			&ticket.Name,
			&ticket.EventName,
			&price,
			&ticket.Stock,
			&status,
			&ticket.MaxPerTransaction,
			&ticket.ValidOn,
			&ticket.SaleStartsAt,
			&ticket.SaleEndsAt,
			&ticket.EventStatus,
		); err != nil {
			return nil, fmt.Errorf("reservation.Repo.Save: lockTickets.Scan: %w", err)
		}

		amount, err := numericToDecimal(price)
		if err != nil {
			return nil, fmt.Errorf("reservation.Repo.Save: lockTickets.Price: %w", err)
		}

		ticket.Price = amount
		if status != nil {
			ticket.Status = entity.TicketStatus(*status)
		}
		ticket.ValidOn = ticket.ValidOn.UTC()
		tickets[ticket.ID] = ticket
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reservation.Repo.Save: lockTickets.Rows: %w", err)
	}

	return tickets, nil
}

func writeStock(ctx context.Context, tx pgx.Tx, stock entity.TicketStock) error {
	var status any
	if stock.Status != "" {
		status = string(stock.Status)
	}

	commandTag, err := tx.Exec(ctx, `
		UPDATE tickets
		SET stock = $2,
			status = $3,
			updated_at = $4
		WHERE id = $1
			AND deleted_at IS NULL
	`, stock.ID, stock.Stock, status, stock.UpdatedAt)
	if err != nil {
		return fmt.Errorf("reservation.Repo.Save: writeStock: %w", err)
	}

	if commandTag.RowsAffected() != 1 {
		return fmt.Errorf("reservation.Repo.Save: writeStock: ticket %s was not updated", stock.ID)
	}

	return nil
}

func writeStatus(ctx context.Context, tx pgx.Tx, item entity.ReservedItem) error {
	commandTag, err := tx.Exec(ctx, `
		UPDATE ticket_reservations
		SET status = $2,
			updated_at = $3
		WHERE id = $1
	`, item.ID, item.Status, item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("reservation.Repo.Save: writeStatus: %w", err)
	}

	if commandTag.RowsAffected() != 1 {
		return fmt.Errorf("reservation.Repo.Save: writeStatus: reservation %s was not updated", item.ID)
	}

	return nil
}

func insertReservation(ctx context.Context, builder sq.StatementBuilderType, tx pgx.Tx, orderID string, item entity.ReservedItem) error {
	query, args, err := builder.Insert("ticket_reservations").
		Columns("id", "order_id", "ticket_id", "quantity", "price", "ticket_name", "event_name", "valid_on", "status", "created_at", "updated_at").
		Values(item.ID, orderID, item.TicketID, item.Quantity, decimalToNumeric(item.Price), item.TicketName, item.EventName, item.ValidOn, item.Status, item.CreatedAt, item.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("reservation.Repo.Save: insertReservation.ToSql: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("reservation.Repo.Save: insertReservation.Exec: %w", err)
	}

	return nil
}

func numericToDecimal(value pgtype.Numeric) (decimal.Decimal, error) {
	if !value.Valid || value.NaN || value.InfinityModifier != pgtype.Finite || value.Int == nil {
		return decimal.Decimal{}, errors.New("invalid ticket price")
	}

	return decimal.NewFromBigInt(value.Int, value.Exp), nil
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
