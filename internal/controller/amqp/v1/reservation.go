package v1

import (
	"context"
	"fmt"

	"github.com/rojakkurniawan/concertic-event-service/internal/controller/amqp/v1/request"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/amqp/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

func (r *V1) reserve(ctx context.Context, body []byte) (Reply, error) {
	var message request.Reserve
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Reservation.reserve: json.Unmarshal: %w", err)
	}

	items := make([]entity.ReserveItem, 0, len(message.Items))
	for _, item := range message.Items {
		items = append(items, entity.ReserveItem{
			TicketID: item.TicketID,
			Quantity: item.Quantity,
		})
	}

	reservation, err := r.reservations.Reserve(ctx, entity.Reserve{
		OrderID: message.OrderID,
		Items:   items,
	})
	if err != nil {
		return r.reservationError(message.OrderID, err, "v1.Reservation.reserve")
	}

	return Reply{RoutingKey: QueueReserved, Body: response.NewReserved(reservation)}, nil
}

func (r *V1) release(ctx context.Context, body []byte) (Reply, error) {
	var message request.Order
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Reservation.release: json.Unmarshal: %w", err)
	}

	if err := r.reservations.Release(ctx, message.OrderID); err != nil {
		return r.reservationError(message.OrderID, err, "v1.Reservation.release")
	}

	return Reply{RoutingKey: QueueReleased, Body: response.Order{OrderID: message.OrderID}}, nil
}

func (r *V1) consume(ctx context.Context, body []byte) (Reply, error) {
	var message request.Order
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Reservation.consume: json.Unmarshal: %w", err)
	}

	if err := r.reservations.Consume(ctx, message.OrderID); err != nil {
		return r.reservationError(message.OrderID, err, "v1.Reservation.consume")
	}

	return Reply{RoutingKey: QueueConsumed, Body: response.Order{OrderID: message.OrderID}}, nil
}

func (r *V1) refund(ctx context.Context, body []byte) (Reply, error) {
	var message request.Order
	if err := decode(body, &message); err != nil {
		return Reply{}, fmt.Errorf("v1.Reservation.refund: json.Unmarshal: %w", err)
	}

	if err := r.reservations.Refund(ctx, message.OrderID); err != nil {
		return r.reservationError(message.OrderID, err, "v1.Reservation.refund")
	}

	return Reply{RoutingKey: QueueRefunded, Body: response.Order{OrderID: message.OrderID}}, nil
}
