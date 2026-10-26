// Package usecase defines contracts for application business logic.
package usecase

import (
	"context"

	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

type (
	// Event defines business operations for concert events.
	Event interface {
		Create(ctx context.Context, organizerID string, input entity.EventCreate) (entity.Event, error)
		GetPublicByID(ctx context.Context, eventID string) (entity.Event, error)
		ListPublic(ctx context.Context, query entity.EventListQuery) (entity.EventList, error)
		GetOwned(ctx context.Context, organizerID, eventID string) (entity.Event, error)
		ListOwned(ctx context.Context, organizerID string, query entity.EventListQuery) (entity.EventList, error)
		Update(ctx context.Context, organizerID, eventID string, update entity.EventUpdate) (entity.Event, error)
		Publish(ctx context.Context, organizerID, eventID string) (entity.Event, error)
		Unpublish(ctx context.Context, organizerID, eventID string) (entity.Event, error)
		Cancel(ctx context.Context, organizerID, eventID string) (entity.Event, error)
		Complete(ctx context.Context, organizerID, eventID string) (entity.Event, error)
		Delete(ctx context.Context, organizerID, eventID string) error
	}

	// Ticket defines business operations for event ticket types.
	Ticket interface {
		Create(ctx context.Context, organizerID, eventID string, input entity.TicketCreate) (entity.Ticket, error)
		GetPublic(ctx context.Context, eventID, ticketID string) (entity.Ticket, error)
		ListPublic(ctx context.Context, eventID string, query entity.TicketListQuery) (entity.TicketList, error)
		GetOwned(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error)
		ListOwned(ctx context.Context, organizerID, eventID string, query entity.TicketListQuery) (entity.TicketList, error)
		Update(ctx context.Context, organizerID, eventID, ticketID string, update entity.TicketUpdate) (entity.Ticket, error)
		Open(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error)
		Pause(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error)
		End(ctx context.Context, organizerID, eventID, ticketID string) (entity.Ticket, error)
		Delete(ctx context.Context, organizerID, eventID, ticketID string) error
	}

	// Reservation defines stock holds created for orders.
	Reservation interface {
		Reserve(ctx context.Context, input entity.Reserve) (entity.Reservation, error)
		Release(ctx context.Context, orderID string) error
		Consume(ctx context.Context, orderID string) error
		Refund(ctx context.Context, orderID string) error
	}
)
