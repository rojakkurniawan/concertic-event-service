package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

// Reserved is the stock.reserved reply.
type Reserved struct {
	OrderID string         `json:"order_id"`
	Items   []ReservedItem `json:"items"`
}

// ReservedItem is one ticket snapshot in a stock.reserved reply.
type ReservedItem struct {
	TicketID   string    `json:"ticket_id"`
	Quantity   int       `json:"quantity"`
	Price      string    `json:"price"`
	TicketName string    `json:"ticket_name"`
	EventName  string    `json:"event_name"`
	ValidOn    time.Time `json:"valid_on"`
}

// Rejected is the stock.rejected reply.
type Rejected struct {
	OrderID string `json:"order_id"`
	Reason  string `json:"reason"`
}

// Order identifies an order in stock.released, stock.consumed, and stock.refunded replies.
type Order struct {
	OrderID string `json:"order_id"`
}

// NewRejected creates a stock.rejected reply.
func NewRejected(orderID, reason string) Rejected {
	return Rejected{
		OrderID: orderID,
		Reason:  reason,
	}
}

// NewReserved converts a reservation into a stock.reserved reply.
func NewReserved(reservation entity.Reservation) Reserved {
	items := make([]ReservedItem, 0, len(reservation.Items))

	for _, item := range reservation.Items {
		items = append(items, ReservedItem{
			TicketID:   item.TicketID,
			Quantity:   item.Quantity,
			Price:      item.Price.String(),
			TicketName: item.TicketName,
			EventName:  item.EventName,
			ValidOn:    item.ValidOn.UTC(),
		})
	}

	return Reserved{
		OrderID: reservation.OrderID,
		Items:   items,
	}
}
