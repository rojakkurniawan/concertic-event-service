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

	TicketRepo interface {
		Store(ctx context.Context, ticket *entity.Ticket) error
		GetByID(ctx context.Context, id string) (entity.Ticket, error)
		List(ctx context.Context, query TicketListQuery) ([]entity.Ticket, int64, error)
		Update(ctx context.Context, ticket *entity.Ticket) error
		SoftDelete(ctx context.Context, id string, at time.Time) error
		EndByEventID(ctx context.Context, eventID string, at time.Time) error
		PauseOnSaleByEventID(ctx context.Context, eventID string, at time.Time) error
		CountValidOnOutside(ctx context.Context, eventID string, start, end time.Time) (int64, error)
	}

	SessionRepo interface {
		IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
	}
)

// TicketListQuery contains persistence filters for ticket collections.
type TicketListQuery struct {
	EventID string
	Status  entity.TicketStatus
	Search  string
	Limit   uint64
	Offset  uint64
}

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
