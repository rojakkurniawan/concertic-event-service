package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// TicketStatus represents the sale state of a ticket type.
type TicketStatus string

const (
	// TicketStatusNotStarted identifies a ticket whose sale has not opened.
	TicketStatusNotStarted TicketStatus = "not_started"

	// TicketStatusOnSale identifies a ticket that can be purchased.
	TicketStatusOnSale TicketStatus = "on_sale"

	// TicketStatusPaused identifies a ticket whose sale is temporarily held.
	TicketStatusPaused TicketStatus = "paused"

	// TicketStatusSoldOut identifies a ticket with no remaining stock.
	TicketStatusSoldOut TicketStatus = "sold_out"

	// TicketStatusEnded identifies a ticket whose sale window is closed.
	TicketStatusEnded TicketStatus = "ended"
)

// Valid reports whether the status is supported by the application.
func (s TicketStatus) Valid() bool {
	switch s {
	case TicketStatusNotStarted, TicketStatusOnSale, TicketStatusPaused, TicketStatusSoldOut, TicketStatusEnded:
		return true
	default:
		return false
	}
}

// EffectiveTicketStatus derives the buyer-facing status from the sale window.
func EffectiveTicketStatus(status TicketStatus, eventPublished bool, stock int, saleStarts, saleEnds *time.Time, now time.Time) TicketStatus {
	if status == TicketStatusPaused || status == TicketStatusEnded {
		return status
	}

	if !eventPublished {
		return TicketStatusNotStarted
	}

	now = now.UTC()
	if saleEnds != nil && !now.Before(saleEnds.UTC()) {
		return TicketStatusEnded
	}

	if saleStarts != nil && now.Before(saleStarts.UTC()) {
		return TicketStatusNotStarted
	}

	if stock <= 0 {
		return TicketStatusSoldOut
	}

	return TicketStatusOnSale
}

// Ticket represents one sellable ticket type for a concert event.
type Ticket struct {
	ID                string
	EventID           string
	Category          *string
	Name              string
	Price             decimal.Decimal
	Stock             int
	Status            TicketStatus
	IsBundle          bool
	BundleAmount      int
	MaxPerTransaction int
	ValidOn           time.Time
	SaleStartsAt      *time.Time
	SaleEndsAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// TicketCreate contains fields required to create a ticket type.
type TicketCreate struct {
	Category          *string
	Name              string
	Price             string
	Stock             int
	IsBundle          bool
	BundleAmount      *int
	MaxPerTransaction *int
	ValidOn           time.Time
	SaleStartsAt      *time.Time
	SaleEndsAt        *time.Time
}

// TicketUpdate contains optional fields for updating a ticket type.
type TicketUpdate struct {
	Category          *string
	Name              *string
	Price             *string
	Stock             *int
	IsBundle          *bool
	BundleAmount      *int
	MaxPerTransaction *int
	ValidOn           *time.Time
	SaleStartsAt      *time.Time
	SaleEndsAt        *time.Time
}

// HasChanges reports whether the update contains at least one field.
func (u TicketUpdate) HasChanges() bool {
	return u.Category != nil ||
		u.Name != nil ||
		u.Price != nil ||
		u.Stock != nil ||
		u.IsBundle != nil ||
		u.BundleAmount != nil ||
		u.MaxPerTransaction != nil ||
		u.ValidOn != nil ||
		u.SaleStartsAt != nil ||
		u.SaleEndsAt != nil
}

// TicketListQuery contains pagination and filter options for ticket collections.
type TicketListQuery struct {
	Status TicketStatus
	Search string
	Page   int
	Limit  int
}

// TicketList contains a paginated collection of tickets.
type TicketList struct {
	Items []Ticket
	Page  int
	Limit int
	Total int64
}
