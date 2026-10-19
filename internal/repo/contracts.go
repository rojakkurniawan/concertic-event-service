package repo

import (
	"context"
	"time"

	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

type (
	EventRepo interface {
		Store(ctx context.Context, event *entity.Event) error
		GetByID(ctx context.Context, id string) (entity.Event, error)
		List(ctx context.Context, query EventListQuery) ([]entity.Event, int64, error)
		Update(ctx context.Context, event *entity.Event) error
		SoftDelete(ctx context.Context, id string, at time.Time) error
	}

	SessionRepo interface {
		IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
	}
)

// EventListQuery contains persistence filters for event collections.
type EventListQuery struct {
	OrganizerID   string
	Status        entity.EventStatus
	Search        string
	City          string
	Limit         uint64
	Offset        uint64
	UpcomingFirst bool
}
