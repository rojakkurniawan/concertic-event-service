package v1

import (
	"context"

	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
)

const (
	// Exchange is the direct exchange for stock commands and replies.
	Exchange = "concertic.stock"

	// QueueReserve is the stock.reserve command queue.
	QueueReserve = "stock.reserve"
	// QueueReserved is the stock.reserved reply queue.
	QueueReserved = "stock.reserved"
	// QueueRejected is the stock.rejected reply queue.
	QueueRejected = "stock.rejected"
	// QueueRelease is the stock.release command queue.
	QueueRelease = "stock.release"
	// QueueReleased is the stock.released reply queue.
	QueueReleased = "stock.released"
	// QueueConsume is the stock.consume command queue.
	QueueConsume = "stock.consume"
	// QueueConsumed is the stock.consumed reply queue.
	QueueConsumed = "stock.consumed"
	// QueueRefund is the stock.refund command queue.
	QueueRefund = "stock.refund"
	// QueueRefunded is the stock.refunded reply queue.
	QueueRefunded = "stock.refunded"
)

// Handler handles one stock command body and returns the reply to publish.
type Handler func(ctx context.Context, body []byte) (Reply, error)

// Reply is the message a handler wants published.
type Reply struct {
	RoutingKey string
	Body       any
}

// NewRoutes registers version 1 stock command handlers.
func NewRoutes(reservations usecase.Reservation) map[string]Handler {
	r := &V1{reservations: reservations}

	return map[string]Handler{
		QueueReserve: r.reserve,
		QueueRelease: r.release,
		QueueConsume: r.consume,
		QueueRefund:  r.refund,
	}
}

// Queues returns every stock queue that must be declared.
func Queues() []string {
	return []string{
		QueueReserve,
		QueueReserved,
		QueueRejected,
		QueueRelease,
		QueueReleased,
		QueueConsume,
		QueueConsumed,
		QueueRefund,
		QueueRefunded,
	}
}
