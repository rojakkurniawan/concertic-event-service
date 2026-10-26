package reservation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
)

// UseCase implements stock reservation for orders.
type UseCase struct {
	reservations repo.ReservationRepo
}

// New creates a reservation use case.
func New(reservations repo.ReservationRepo) usecase.Reservation {
	return &UseCase{reservations: reservations}
}

// Reserve holds stock for every item in an order.
// The same order reserves stock only once.
func (uc *UseCase) Reserve(ctx context.Context, input entity.Reserve) (entity.Reservation, error) {
	orderID, err := parseID("order_id", input.OrderID)
	if err != nil {
		return entity.Reservation{}, err
	}

	items, err := normalizeItems(input.Items)
	if err != nil {
		return entity.Reservation{}, err
	}

	var reserved []entity.ReservedItem

	err = uc.reservations.Save(ctx, orderID, func(view repo.ReservationView) (repo.ReservationSave, error) {
		if len(view.Existing) > 0 {
			matched, err := matchHeld(view.Existing, items)
			if err != nil {
				return repo.ReservationSave{}, err
			}

			reserved = matched
			return repo.ReservationSave{}, nil
		}

		tickets, err := view.Tickets(ticketIDs(items))
		if err != nil {
			return repo.ReservationSave{}, err
		}

		now := time.Now().UTC()
		inserts := make([]entity.ReservedItem, 0, len(items))
		stocks := make([]entity.TicketStock, 0, len(items))

		for _, item := range items {
			ticket, ok := tickets[item.TicketID]
			if !ok {
				return repo.ReservationSave{}, entity.InvalidRequest("ticket not found")
			}

			stock, err := heldStock(ticket, item.Quantity, now)
			if err != nil {
				return repo.ReservationSave{}, err
			}

			row := entity.ReservedItem{
				ID:         uuid.New().String(),
				TicketID:   ticket.ID,
				Quantity:   item.Quantity,
				Price:      ticket.Price,
				TicketName: ticket.Name,
				ValidOn:    ticket.ValidOn.UTC(),
				Status:     entity.ReservationStatusHeld,
				CreatedAt:  now,
				UpdatedAt:  now,
			}

			inserts = append(inserts, row)
			stocks = append(stocks, stock)
		}

		reserved = inserts
		return repo.ReservationSave{Inserts: inserts, Stocks: stocks}, nil
	})
	if err != nil {
		return entity.Reservation{}, usecaseError("Reserve", err)
	}

	return entity.Reservation{OrderID: orderID, Items: reserved}, nil
}

// Release returns held stock for an order.
// Releasing the same order again does not increase stock.
func (uc *UseCase) Release(ctx context.Context, orderID string) error {
	orderID, err := parseID("order_id", orderID)
	if err != nil {
		return err
	}

	err = uc.reservations.Save(ctx, orderID, func(view repo.ReservationView) (repo.ReservationSave, error) {
		held, err := releasable(view.Existing)
		if err != nil || len(held) == 0 {
			return repo.ReservationSave{}, err
		}

		tickets, err := view.Tickets(reservedTicketIDs(held))
		if err != nil {
			return repo.ReservationSave{}, err
		}

		now := time.Now().UTC()
		stocks := make([]entity.TicketStock, 0, len(held))
		updates := make([]entity.ReservedItem, 0, len(held))

		for _, item := range held {
			ticket, ok := tickets[item.TicketID]
			if !ok {
				return repo.ReservationSave{}, entity.InvalidRequest("ticket not found")
			}

			stocks = append(stocks, returnedStock(ticket, item.Quantity, now))
			item.Status = entity.ReservationStatusReleased
			item.UpdatedAt = now
			updates = append(updates, item)
		}

		return repo.ReservationSave{Stocks: stocks, Updates: updates}, nil
	})

	return usecaseError("Release", err)
}

// Consume marks a held reservation as paid without changing stock.
// Consuming the same order again does not change stock.
func (uc *UseCase) Consume(ctx context.Context, orderID string) error {
	orderID, err := parseID("order_id", orderID)
	if err != nil {
		return err
	}

	err = uc.reservations.Save(ctx, orderID, func(view repo.ReservationView) (repo.ReservationSave, error) {
		held, err := consumable(view.Existing)
		if err != nil || len(held) == 0 {
			return repo.ReservationSave{}, err
		}

		now := time.Now().UTC()
		updates := make([]entity.ReservedItem, 0, len(held))

		for _, item := range held {
			item.Status = entity.ReservationStatusConsumed
			item.UpdatedAt = now
			updates = append(updates, item)
		}

		return repo.ReservationSave{Updates: updates}, nil
	})

	return usecaseError("Consume", err)
}

// Refund returns consumed stock for an order exactly once.
// Held reservations are not refunded.
func (uc *UseCase) Refund(ctx context.Context, orderID string) error {
	orderID, err := parseID("order_id", orderID)
	if err != nil {
		return err
	}

	err = uc.reservations.Save(ctx, orderID, func(view repo.ReservationView) (repo.ReservationSave, error) {
		consumed, err := refundable(view.Existing)
		if err != nil || len(consumed) == 0 {
			return repo.ReservationSave{}, err
		}

		tickets, err := view.Tickets(reservedTicketIDs(consumed))
		if err != nil {
			return repo.ReservationSave{}, err
		}

		now := time.Now().UTC()
		stocks := make([]entity.TicketStock, 0, len(consumed))
		updates := make([]entity.ReservedItem, 0, len(consumed))

		for _, item := range consumed {
			ticket, ok := tickets[item.TicketID]
			if !ok {
				return repo.ReservationSave{}, entity.InvalidRequest("ticket not found")
			}

			stocks = append(stocks, returnedStock(ticket, item.Quantity, now))
			item.Status = entity.ReservationStatusReleased
			item.UpdatedAt = now
			updates = append(updates, item)
		}

		return repo.ReservationSave{Stocks: stocks, Updates: updates}, nil
	})

	return usecaseError("Refund", err)
}

func usecaseError(op string, err error) error {
	if err == nil {
		return nil
	}

	var invalid entity.InvalidRequestError
	if errors.As(err, &invalid) {
		return err
	}

	return fmt.Errorf("reservation.UseCase.%s: %w", op, err)
}

func parseID(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	parsed, err := uuid.Parse(value)
	if err != nil {
		return "", entity.InvalidRequest(field + " must be a valid UUID")
	}

	return parsed.String(), nil
}

func normalizeItems(items []entity.ReserveItem) ([]entity.ReserveItem, error) {
	if len(items) == 0 {
		return nil, entity.InvalidRequest("at least one ticket is required")
	}

	seen := make(map[string]struct{}, len(items))
	normalized := make([]entity.ReserveItem, 0, len(items))

	for _, item := range items {
		ticketID, err := parseID("ticket_id", item.TicketID)
		if err != nil {
			return nil, err
		}

		if _, exists := seen[ticketID]; exists {
			return nil, entity.InvalidRequest("ticket_id must be unique in one reservation")
		}

		seen[ticketID] = struct{}{}

		if item.Quantity < 1 {
			return nil, entity.InvalidRequest("quantity must be at least 1")
		}

		normalized = append(normalized, entity.ReserveItem{
			TicketID: ticketID,
			Quantity: item.Quantity,
		})
	}

	return normalized, nil
}

func ticketIDs(items []entity.ReserveItem) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.TicketID)
	}

	return ids
}

func reservedTicketIDs(items []entity.ReservedItem) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.TicketID)
	}

	return ids
}

func reservable(ticket entity.ReservableTicket, quantity int, now time.Time) error {
	if ticket.EventStatus != entity.EventStatusPublished || ticket.Status != entity.TicketStatusOnSale {
		return entity.InvalidRequest("ticket is not on sale")
	}

	if ticket.SaleStartsAt != nil && now.Before(ticket.SaleStartsAt.UTC()) {
		return entity.InvalidRequest("sale has not started")
	}

	if ticket.SaleEndsAt != nil && !now.Before(ticket.SaleEndsAt.UTC()) {
		return entity.InvalidRequest("sale window has ended")
	}

	if quantity > ticket.MaxPerTransaction {
		return entity.InvalidRequest("quantity exceeds max_per_transaction")
	}

	if ticket.Stock < quantity {
		return entity.InvalidRequest("insufficient stock")
	}

	return nil
}

func heldStock(ticket entity.ReservableTicket, quantity int, now time.Time) (entity.TicketStock, error) {
	if err := reservable(ticket, quantity, now); err != nil {
		return entity.TicketStock{}, err
	}

	stock := ticket.Stock - quantity
	status := ticket.Status
	if stock == 0 {
		status = entity.TicketStatusSoldOut
	}

	return entity.TicketStock{
		ID:        ticket.ID,
		Stock:     stock,
		Status:    status,
		UpdatedAt: now,
	}, nil
}

func returnedStock(ticket entity.ReservableTicket, quantity int, now time.Time) entity.TicketStock {
	status := ticket.Status
	if status == entity.TicketStatusSoldOut {
		status = entity.TicketStatusPaused
	}

	return entity.TicketStock{
		ID:        ticket.ID,
		Stock:     ticket.Stock + quantity,
		Status:    status,
		UpdatedAt: now,
	}
}

func matchHeld(existing []entity.ReservedItem, requested []entity.ReserveItem) ([]entity.ReservedItem, error) {
	if len(existing) != len(requested) {
		return nil, entity.InvalidRequest("order already has a reservation")
	}

	quantities := make(map[string]int, len(requested))
	for _, item := range requested {
		quantities[item.TicketID] = item.Quantity
	}

	for _, item := range existing {
		if item.Status != entity.ReservationStatusHeld {
			return nil, entity.InvalidRequest("reservation is no longer held")
		}

		quantity, ok := quantities[item.TicketID]
		if !ok || quantity != item.Quantity {
			return nil, entity.InvalidRequest("order already has a reservation")
		}
	}

	return existing, nil
}

func releasable(existing []entity.ReservedItem) ([]entity.ReservedItem, error) {
	if len(existing) == 0 {
		return nil, entity.InvalidRequest("reservation not found")
	}

	held := make([]entity.ReservedItem, 0, len(existing))
	released := 0

	for _, item := range existing {
		switch item.Status {
		case entity.ReservationStatusHeld:
			held = append(held, item)
		case entity.ReservationStatusReleased:
			released++
		}
	}

	if len(held) == 0 {
		if released == len(existing) {
			return nil, nil
		}

		return nil, entity.InvalidRequest("reservation is not held")
	}

	return held, nil
}

func consumable(existing []entity.ReservedItem) ([]entity.ReservedItem, error) {
	if len(existing) == 0 {
		return nil, entity.InvalidRequest("reservation not found")
	}

	held := make([]entity.ReservedItem, 0, len(existing))
	consumed := 0

	for _, item := range existing {
		switch item.Status {
		case entity.ReservationStatusHeld:
			held = append(held, item)
		case entity.ReservationStatusConsumed:
			consumed++
		default:
			return nil, entity.InvalidRequest("reservation is not held")
		}
	}

	if len(held) == 0 {
		if consumed == len(existing) {
			return nil, nil
		}

		return nil, entity.InvalidRequest("reservation is not held")
	}

	return held, nil
}

func refundable(existing []entity.ReservedItem) ([]entity.ReservedItem, error) {
	if len(existing) == 0 {
		return nil, entity.InvalidRequest("reservation not found")
	}

	consumed := make([]entity.ReservedItem, 0, len(existing))
	released := 0

	for _, item := range existing {
		switch item.Status {
		case entity.ReservationStatusConsumed:
			consumed = append(consumed, item)
		case entity.ReservationStatusReleased:
			released++
		default:
			return nil, entity.InvalidRequest("reservation is not consumed")
		}
	}

	if len(consumed) == 0 {
		if released == len(existing) {
			return nil, nil
		}

		return nil, entity.InvalidRequest("reservation is not consumed")
	}

	return consumed, nil
}
