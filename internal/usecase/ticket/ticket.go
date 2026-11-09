package ticket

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
	"github.com/shopspring/decimal"
)

const (
	_minName                  = 2
	_maxName                  = 255
	_maxCategory              = 100
	_defaultMaxPerTransaction = 1
	_minBundleAmount          = 2
	_defaultPage              = 1
	_defaultLimit             = 20
	_maxLimit                 = 100
)

var maxPrice = decimal.New(999999999999, 0)

// UseCase implements ticket operations.
type UseCase struct {
	tickets repo.TicketRepo
	events  repo.EventRepo
}

// New creates a ticket use case.
func New(tickets repo.TicketRepo, events repo.EventRepo) usecase.Ticket {
	return &UseCase{tickets: tickets, events: events}
}

// Create validates and persists a ticket type that is not yet on sale.
func (uc *UseCase) Create(ctx context.Context, organizerID, eventID string, input entity.TicketCreate) (entity.Ticket, error) {
	event, err := uc.ownedEvent(ctx, organizerID, eventID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if err := editableEvent(event); err != nil {
		return entity.Ticket{}, err
	}

	if !event.StartsAt.After(time.Now().UTC()) {
		return entity.Ticket{}, entity.InvalidRequest("tickets cannot be added after the event has started")
	}

	name, err := requiredText("name", input.Name, _minName, _maxName)
	if err != nil {
		return entity.Ticket{}, err
	}

	category, err := optionalPointer("category", input.Category, _maxCategory)
	if err != nil {
		return entity.Ticket{}, err
	}

	price, err := parsePrice(input.Price)
	if err != nil {
		return entity.Ticket{}, err
	}

	if input.Stock < 0 {
		return entity.Ticket{}, entity.InvalidRequest("stock must be greater than or equal to 0")
	}

	isBundle, bundleAmount, err := normalizeBundle(input.IsBundle, input.BundleAmount)
	if err != nil {
		return entity.Ticket{}, err
	}

	maxPerTransaction, err := normalizeMaxPerTransaction(input.MaxPerTransaction)
	if err != nil {
		return entity.Ticket{}, err
	}

	validOn, err := normalizeValidOn(input.ValidOn, event)
	if err != nil {
		return entity.Ticket{}, err
	}

	saleStartsAt, saleEndsAt, err := normalizeSaleWindow(input.SaleStartsAt, input.SaleEndsAt, event.StartsAt)
	if err != nil {
		return entity.Ticket{}, err
	}

	now := time.Now().UTC()
	ticket := entity.Ticket{
		ID:                uuid.New().String(),
		EventID:           event.ID,
		Category:          category,
		Name:              name,
		Price:             price,
		Stock:             input.Stock,
		Status:            "",
		IsBundle:          isBundle,
		BundleAmount:      bundleAmount,
		MaxPerTransaction: maxPerTransaction,
		ValidOn:           validOn,
		SaleStartsAt:      saleStartsAt,
		SaleEndsAt:        saleEndsAt,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := uc.tickets.Store(ctx, &ticket); err != nil {
		return entity.Ticket{}, fmt.Errorf("ticket.UseCase.Create: uc.tickets.Store: %w", err)
	}

	return presentTicket(ticket, event), nil
}

// GetPublic returns a ticket for an event that is visible in the catalog.
func (uc *UseCase) GetPublic(ctx context.Context, eventID, ticketID string) (entity.Ticket, error) {
	event, err := uc.publicEvent(ctx, eventID)
	if err != nil {
		return entity.Ticket{}, err
	}

	ticket, err := uc.ticketForEvent(ctx, eventID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	return presentTicket(ticket, event), nil
}

// ListPublic returns tickets for an event that is visible in the catalog.
func (uc *UseCase) ListPublic(ctx context.Context, eventID string, query entity.TicketListQuery) (entity.TicketList, error) {
	event, err := uc.publicEvent(ctx, eventID)
	if err != nil {
		return entity.TicketList{}, err
	}

	return uc.list(ctx, event, query)
}

// GetOwned returns a ticket on an event owned by the organizer.
func (uc *UseCase) GetOwned(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error) {
	event, err := uc.ownedEvent(ctx, organizerID, eventID)
	if err != nil {
		return entity.Ticket{}, err
	}

	ticket, err := uc.ticketForEvent(ctx, eventID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	return presentTicket(ticket, event), nil
}

// ListOwned returns tickets on an event owned by the organizer.
func (uc *UseCase) ListOwned(ctx context.Context, organizerID, eventID string, query entity.TicketListQuery) (entity.TicketList, error) {
	event, err := uc.ownedEvent(ctx, organizerID, eventID)
	if err != nil {
		return entity.TicketList{}, err
	}

	return uc.list(ctx, event, query)
}

// Update applies field changes to a ticket that is still manageable.
func (uc *UseCase) Update(ctx context.Context, organizerID, eventID, ticketID string, update entity.TicketUpdate) (entity.Ticket, error) {
	if !update.HasChanges() {
		return entity.Ticket{}, entity.InvalidRequest("at least one field is required")
	}

	event, err := uc.ownedEvent(ctx, organizerID, eventID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if err := editableEvent(event); err != nil {
		return entity.Ticket{}, err
	}

	ticket, err := uc.ticketForEvent(ctx, event.ID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if ticket.Status == entity.TicketStatusEnded {
		return entity.Ticket{}, entity.InvalidRequest("ended tickets cannot be updated")
	}

	if err := applyUpdate(&ticket, update, event); err != nil {
		return entity.Ticket{}, err
	}

	ticket.UpdatedAt = time.Now().UTC()

	if err := uc.tickets.Update(ctx, &ticket); err != nil {
		if errors.Is(err, entity.ErrTicketNotFound) {
			return entity.Ticket{}, entity.ErrTicketNotFound
		}

		return entity.Ticket{}, fmt.Errorf("ticket.UseCase.Update: uc.tickets.Update: %w", err)
	}

	return presentTicket(ticket, event), nil
}

// Open puts a ticket on sale.
func (uc *UseCase) Open(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error) {
	event, ticket, err := uc.managedTicket(ctx, organizerID, eventID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if ticket.Status == entity.TicketStatusOnSale {
		return presentTicket(ticket, event), nil
	}

	if event.Status != entity.EventStatusPublished {
		return entity.Ticket{}, entity.InvalidRequest("only tickets on a published event can go on sale")
	}

	if !event.StartsAt.After(time.Now().UTC()) {
		return entity.Ticket{}, entity.InvalidRequest("tickets cannot go on sale after the event has started")
	}

	switch ticket.Status {
	case "", entity.TicketStatusNotStarted, entity.TicketStatusPaused:
	default:
		return entity.Ticket{}, entity.InvalidRequest("ended tickets cannot go on sale")
	}

	if ticket.Stock <= 0 {
		return entity.Ticket{}, entity.InvalidRequest("stock must be greater than zero to open a ticket")
	}

	now := time.Now().UTC()
	if ticket.SaleStartsAt != nil && now.Before(ticket.SaleStartsAt.UTC()) {
		return entity.Ticket{}, entity.InvalidRequest("sale has not started")
	}

	if ticket.SaleEndsAt != nil && !now.Before(ticket.SaleEndsAt.UTC()) {
		return entity.Ticket{}, entity.InvalidRequest("sale window has ended")
	}

	ticket.Status = ""
	ticket.UpdatedAt = now

	if err := uc.save(ctx, &ticket, "Open"); err != nil {
		return entity.Ticket{}, err
	}

	return presentTicket(ticket, event), nil
}

// Pause holds an on-sale ticket.
func (uc *UseCase) Pause(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error) {
	event, ticket, err := uc.managedTicket(ctx, organizerID, eventID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if err := editableEvent(event); err != nil {
		return entity.Ticket{}, err
	}

	if ticket.Status == entity.TicketStatusPaused {
		return presentTicket(ticket, event), nil
	}

	if presentTicket(ticket, event).Status != entity.TicketStatusOnSale {
		return entity.Ticket{}, entity.InvalidRequest("only tickets on sale can be paused")
	}

	ticket.Status = entity.TicketStatusPaused
	ticket.UpdatedAt = time.Now().UTC()

	if err := uc.save(ctx, &ticket, "Pause"); err != nil {
		return entity.Ticket{}, err
	}

	return presentTicket(ticket, event), nil
}

// End closes a ticket sale. Remaining stock is left unchanged.
func (uc *UseCase) End(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error) {
	event, ticket, err := uc.managedTicket(ctx, organizerID, eventID, ticketID)
	if err != nil {
		return entity.Ticket{}, err
	}

	if ticket.Status == entity.TicketStatusEnded {
		return presentTicket(ticket, event), nil
	}

	ticket.Status = entity.TicketStatusEnded
	ticket.UpdatedAt = time.Now().UTC()

	if err := uc.save(ctx, &ticket, "End"); err != nil {
		return entity.Ticket{}, err
	}

	return presentTicket(ticket, event), nil
}

// Delete archives a ticket owned by the organizer.
func (uc *UseCase) Delete(ctx context.Context, organizerID, eventID, ticketID string) error {
	if _, err := uc.ownedEvent(ctx, organizerID, eventID); err != nil {
		return err
	}

	ticket, err := uc.ticketForEvent(ctx, eventID, ticketID)
	if err != nil {
		return err
	}

	if err := uc.tickets.SoftDelete(ctx, ticket.ID, time.Now().UTC()); err != nil {
		if errors.Is(err, entity.ErrTicketNotFound) {
			return entity.ErrTicketNotFound
		}

		return fmt.Errorf("ticket.UseCase.Delete: uc.tickets.SoftDelete: %w", err)
	}

	return nil
}

func (uc *UseCase) save(ctx context.Context, ticket *entity.Ticket, action string) error {
	if err := uc.tickets.Update(ctx, ticket); err != nil {
		if errors.Is(err, entity.ErrTicketNotFound) {
			return entity.ErrTicketNotFound
		}

		return fmt.Errorf("ticket.UseCase.%s: uc.tickets.Update: %w", action, err)
	}

	return nil
}

func (uc *UseCase) managedTicket(ctx context.Context, organizerID, eventID, ticketID string) (entity.Event, entity.Ticket, error) {
	event, err := uc.ownedEvent(ctx, organizerID, eventID)
	if err != nil {
		return entity.Event{}, entity.Ticket{}, err
	}

	ticket, err := uc.ticketForEvent(ctx, event.ID, ticketID)
	if err != nil {
		return entity.Event{}, entity.Ticket{}, err
	}

	return event, ticket, nil
}

func (uc *UseCase) list(ctx context.Context, event entity.Event, query entity.TicketListQuery) (entity.TicketList, error) {
	if query.Status != "" && !query.Status.Valid() {
		return entity.TicketList{}, entity.InvalidRequest("status is invalid")
	}

	page, limit := normalizePage(query.Page, query.Limit)
	offset := uint64((page - 1) * limit)
	now := time.Now().UTC()

	items, total, err := uc.tickets.List(ctx, repo.TicketListQuery{
		EventID:        event.ID,
		Status:         query.Status,
		Search:         strings.TrimSpace(query.Search),
		Limit:          uint64(limit),
		Offset:         offset,
		Now:            now,
		EventPublished: event.Status == entity.EventStatusPublished,
	})
	if err != nil {
		return entity.TicketList{}, fmt.Errorf("ticket.UseCase.list: uc.tickets.List: %w", err)
	}

	if items == nil {
		items = []entity.Ticket{}
	}

	for i := range items {
		items[i] = presentTicket(items[i], event)
	}

	return entity.TicketList{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func presentTicket(ticket entity.Ticket, event entity.Event) entity.Ticket {
	ticket.Status = entity.EffectiveTicketStatus(
		ticket.Status,
		event.Status == entity.EventStatusPublished,
		ticket.Stock,
		ticket.SaleStartsAt,
		ticket.SaleEndsAt,
		time.Now().UTC(),
	)
	return ticket
}

func (uc *UseCase) publicEvent(ctx context.Context, eventID string) (entity.Event, error) {
	event, err := uc.events.GetByID(ctx, strings.TrimSpace(eventID))
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("uc.events.GetByID: %w", err)
	}

	if event.Status == entity.EventStatusDraft {
		return entity.Event{}, entity.ErrEventNotFound
	}

	return event, nil
}

func (uc *UseCase) ownedEvent(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	organizerID = strings.TrimSpace(organizerID)
	if organizerID == "" {
		return entity.Event{}, entity.InvalidRequest("organizer ID is required")
	}

	event, err := uc.events.GetByID(ctx, strings.TrimSpace(eventID))
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("uc.events.GetByID: %w", err)
	}

	if event.OrganizerID != organizerID {
		return entity.Event{}, entity.ErrEventNotFound
	}

	return event, nil
}

func (uc *UseCase) ticketForEvent(ctx context.Context, eventID, ticketID string) (entity.Ticket, error) {
	ticket, err := uc.tickets.GetByID(ctx, strings.TrimSpace(ticketID))
	if err != nil {
		if errors.Is(err, entity.ErrTicketNotFound) {
			return entity.Ticket{}, entity.ErrTicketNotFound
		}

		return entity.Ticket{}, fmt.Errorf("uc.tickets.GetByID: %w", err)
	}

	if ticket.EventID != eventID {
		return entity.Ticket{}, entity.ErrTicketNotFound
	}

	return ticket, nil
}

func applyUpdate(ticket *entity.Ticket, update entity.TicketUpdate, event entity.Event) error {
	if update.Name != nil {
		name, err := requiredText("name", *update.Name, _minName, _maxName)
		if err != nil {
			return err
		}

		ticket.Name = name
	}

	if update.Category != nil {
		category, err := optionalPointer("category", update.Category, _maxCategory)
		if err != nil {
			return err
		}

		ticket.Category = category
	}

	if update.Price != nil {
		price, err := parsePrice(*update.Price)
		if err != nil {
			return err
		}

		ticket.Price = price
	}

	if update.Stock != nil {
		if *update.Stock < 0 {
			return entity.InvalidRequest("stock must be greater than or equal to 0")
		}

		ticket.Stock = *update.Stock
	}

	isBundle := ticket.IsBundle
	if update.IsBundle != nil {
		isBundle = *update.IsBundle
	}

	if !isBundle && update.BundleAmount != nil {
		return entity.InvalidRequest("bundle_amount applies only to a bundle")
	}

	var bundleAmount *int
	if update.BundleAmount != nil {
		bundleAmount = update.BundleAmount
	} else if isBundle {
		current := ticket.BundleAmount
		bundleAmount = &current
	}

	normalizedBundle, amount, err := normalizeBundle(isBundle, bundleAmount)
	if err != nil {
		return err
	}

	ticket.IsBundle = normalizedBundle
	ticket.BundleAmount = amount

	if update.MaxPerTransaction != nil {
		maxPerTransaction, err := normalizeMaxPerTransaction(update.MaxPerTransaction)
		if err != nil {
			return err
		}

		ticket.MaxPerTransaction = maxPerTransaction
	}

	if update.ValidOn != nil {
		validOn, err := normalizeValidOn(*update.ValidOn, event)
		if err != nil {
			return err
		}

		ticket.ValidOn = validOn
	}

	saleStartsAt := ticket.SaleStartsAt
	if update.SaleStartsAt != nil {
		saleStartsAt = update.SaleStartsAt
	}

	saleEndsAt := ticket.SaleEndsAt
	if update.SaleEndsAt != nil {
		saleEndsAt = update.SaleEndsAt
	}

	saleStartsAt, saleEndsAt, err = normalizeSaleWindow(saleStartsAt, saleEndsAt, event.StartsAt)
	if err != nil {
		return err
	}

	ticket.SaleStartsAt = saleStartsAt
	ticket.SaleEndsAt = saleEndsAt

	return nil
}

func editableEvent(event entity.Event) error {
	switch event.Status {
	case entity.EventStatusDraft, entity.EventStatusPublished:
		return nil
	default:
		return entity.InvalidRequest("tickets cannot be changed for a cancelled or completed event")
	}
}

func normalizeBundle(isBundle bool, amount *int) (bool, int, error) {
	if !isBundle {
		return false, 1, nil
	}

	if amount == nil || *amount < _minBundleAmount {
		return false, 0, entity.InvalidRequest("bundle_amount must be at least 2 for a bundle")
	}

	return true, *amount, nil
}

func normalizeMaxPerTransaction(value *int) (int, error) {
	if value == nil {
		return _defaultMaxPerTransaction, nil
	}

	if *value < 1 {
		return 0, entity.InvalidRequest("max_per_transaction must be at least 1")
	}

	return *value, nil
}

func normalizeValidOn(value time.Time, event entity.Event) (time.Time, error) {
	if value.IsZero() {
		return time.Time{}, entity.InvalidRequest("valid_on is required")
	}

	validOn := value.UTC()
	day := time.Date(validOn.Year(), validOn.Month(), validOn.Day(), 0, 0, 0, 0, time.UTC)
	start, end := event.AdmissionDates()
	if day.Before(start) || day.After(end) {
		return time.Time{}, entity.InvalidRequest("valid_on must be within the event dates")
	}

	return validOn, nil
}

func normalizeSaleWindow(startsAt, endsAt *time.Time, eventStartsAt time.Time) (*time.Time, *time.Time, error) {
	var start *time.Time
	var end *time.Time

	eventStartsAt = eventStartsAt.UTC()

	if startsAt != nil {
		value := startsAt.UTC()
		if !value.Before(eventStartsAt) {
			return nil, nil, entity.InvalidRequest("sale_starts_at must be before the event start")
		}

		start = &value
	}

	if endsAt != nil {
		value := endsAt.UTC()
		if value.After(eventStartsAt) {
			return nil, nil, entity.InvalidRequest("sale_ends_at must not be after the event start")
		}

		end = &value
	}

	if start != nil && end != nil && !end.After(*start) {
		return nil, nil, entity.InvalidRequest("sale_ends_at must be after sale_starts_at")
	}

	return start, end, nil
}

func parsePrice(raw string) (decimal.Decimal, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return decimal.Decimal{}, entity.InvalidRequest("price is required")
	}

	if strings.ContainsAny(raw, "eE") || strings.HasPrefix(raw, "+") {
		return decimal.Decimal{}, entity.InvalidRequest("price must be a non-negative whole number without fractional digits")
	}

	price, err := decimal.NewFromString(raw)
	if err != nil || price.IsNegative() || !price.Equal(price.Truncate(0)) {
		return decimal.Decimal{}, entity.InvalidRequest("price must be a non-negative whole number without fractional digits")
	}

	if price.GreaterThan(maxPrice) {
		return decimal.Decimal{}, entity.InvalidRequest("price must be at most 999999999999")
	}

	return price, nil
}

func requiredText(field, value string, minLen, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", entity.InvalidRequest(field + " is required")
	}

	if len(value) < minLen {
		return "", entity.InvalidRequest(fmt.Sprintf("%s must contain at least %d characters", field, minLen))
	}

	if len(value) > maxLen {
		return "", entity.InvalidRequest(fmt.Sprintf("%s must contain at most %d characters", field, maxLen))
	}

	return value, nil
}

func optionalPointer(field string, value *string, maxLen int) (*string, error) {
	if value == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}

	if len(trimmed) > maxLen {
		return nil, entity.InvalidRequest(fmt.Sprintf("%s must contain at most %d characters", field, maxLen))
	}

	return &trimmed, nil
}

func normalizePage(page, limit int) (int, int) {
	if page < _defaultPage {
		page = _defaultPage
	}

	if limit <= 0 {
		limit = _defaultLimit
	}

	if limit > _maxLimit {
		limit = _maxLimit
	}

	return page, limit
}
