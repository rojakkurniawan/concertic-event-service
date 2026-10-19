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
)
