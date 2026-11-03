package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// ReservationStatus is the stock hold state of one order item.
type ReservationStatus string

const (
	// ReservationStatusHeld means stock is reserved and not yet paid.
	ReservationStatusHeld ReservationStatus = "held"

	// ReservationStatusConsumed means the reservation was kept after payment.
	ReservationStatusConsumed ReservationStatus = "consumed"

	// ReservationStatusReleased means the held stock was returned.
	ReservationStatusReleased ReservationStatus = "released"
)

// ReserveItem is one ticket quantity requested for an order.
type ReserveItem struct {
	TicketID string
	Quantity int
}

// Reserve contains the stock hold requested for one order.
type Reserve struct {
	OrderID string
	Items   []ReserveItem
}

// ReservedItem is the ticket snapshot stored when stock is held.
type ReservedItem struct {
	ID         string
	TicketID   string
	Quantity   int
	Price      decimal.Decimal
	TicketName string
	EventName  string
	ValidOn    time.Time
	Status     ReservationStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ReservableTicket is the locked ticket state used to decide a stock change.
type ReservableTicket struct {
	ID                string
	Name              string
	EventName         string
	Price             decimal.Decimal
	Stock             int
	Status            TicketStatus
	MaxPerTransaction int
	ValidOn           time.Time
	SaleStartsAt      *time.Time
	SaleEndsAt        *time.Time
	EventStatus       EventStatus
}

// TicketStock is the stock and sale status decided for one ticket.
type TicketStock struct {
	ID        string
	Stock     int
	Status    TicketStatus
	UpdatedAt time.Time
}

// Reservation is the stock hold for one order.
type Reservation struct {
	OrderID string
	Items   []ReservedItem
}
