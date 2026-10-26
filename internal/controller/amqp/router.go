package amqp

import (
	"context"

	v1 "github.com/rojakkurniawan/concertic-event-service/internal/controller/amqp/v1"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-event-service/pkg/rabbitmq/direct/server"
)

const (
	// Exchange is the direct exchange for stock commands and replies.
	Exchange = v1.Exchange
)

// Queues returns every stock queue that must be declared.
func Queues() []string {
	return v1.Queues()
}

// NewRouter registers stock command handlers for the RabbitMQ server.
func NewRouter(reservations usecase.Reservation) map[string]server.Route {
	handlers := v1.NewRoutes(reservations)

	return map[string]server.Route{
		v1.QueueReserve: {Consumer: "event-stock-reserve", Handler: adapt(handlers[v1.QueueReserve])},
		v1.QueueRelease: {Consumer: "event-stock-release", Handler: adapt(handlers[v1.QueueRelease])},
		v1.QueueConsume: {Consumer: "event-stock-consume", Handler: adapt(handlers[v1.QueueConsume])},
		v1.QueueRefund:  {Consumer: "event-stock-refund", Handler: adapt(handlers[v1.QueueRefund])},
	}
}

func adapt(handler v1.Handler) server.Handler {
	return func(ctx context.Context, body []byte) (string, any, error) {
		reply, err := handler(ctx, body)
		if err != nil {
			return "", nil, err
		}

		return reply.RoutingKey, reply.Body, nil
	}
}
