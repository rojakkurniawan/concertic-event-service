package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

// EventResponse represents the standard success envelope for event data.
type EventResponse struct {
	Data Event `json:"data"`
} // @name v1.EventResponse

// EventListResponse represents the paginated success envelope for event collections.
type EventListResponse struct {
	Data []Event  `json:"data"`
	Meta PageMeta `json:"meta"`
} // @name v1.EventListResponse

// PageMeta contains pagination details for list endpoints.
type PageMeta struct {
	Page  int   `json:"page"  examples:"1"`
	Limit int   `json:"limit" examples:"20"`
	Total int64 `json:"total" examples:"100"`
} // @name v1.PageMeta

// Event contains the public event fields returned by the API.
type Event struct {
	ID          string     `json:"id"                  examples:"550e8400-e29b-41d4-a716-446655440000"`
	OrganizerID string     `json:"organizer_id"        examples:"550e8400-e29b-41d4-a716-446655440000"`
	Title       string     `json:"title"               examples:"Summer Night Live"`
	Description string     `json:"description"         examples:"An outdoor concert in Jakarta."`
	BannerURL   *string    `json:"banner_url,omitempty" examples:"https://cdn.example/banner.jpg"`
	Venue       string     `json:"venue"               examples:"Istora Senayan"`
	City        *string    `json:"city,omitempty"      examples:"Jakarta"`
	Province    *string    `json:"province,omitempty"  examples:"DKI Jakarta"`
	StartsAt    time.Time  `json:"starts_at"           examples:"2026-07-01T12:00:00Z"`
	EndsAt      *time.Time `json:"ends_at,omitempty"   examples:"2026-07-01T16:00:00Z"`
	Status      string     `json:"status"              examples:"published"`
	CreatedAt   time.Time  `json:"created_at"          examples:"2026-01-01T00:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at"          examples:"2026-01-01T00:00:00Z"`
} // @name v1.Event

func newEvent(event entity.Event) Event {
	item := Event{
		ID:          event.ID,
		OrganizerID: event.OrganizerID,
		Title:       event.Title,
		Description: event.Description,
		BannerURL:   event.BannerURL,
		Venue:       event.Venue,
		City:        event.City,
		Province:    event.Province,
		StartsAt:    event.StartsAt.UTC(),
		Status:      string(event.Status),
		CreatedAt:   event.CreatedAt.UTC(),
		UpdatedAt:   event.UpdatedAt.UTC(),
	}

	if event.EndsAt != nil {
		endsAt := event.EndsAt.UTC()
		item.EndsAt = &endsAt
	}

	return item
}

// NewEventResponse converts an event entity into an API response using UTC timestamps.
func NewEventResponse(event entity.Event) EventResponse {
	return EventResponse{
		Data: newEvent(event),
	}
}

// NewEventListResponse converts a paginated event list into an API response.
func NewEventListResponse(list entity.EventList) EventListResponse {
	events := make([]Event, 0, len(list.Items))

	for _, event := range list.Items {
		events = append(events, newEvent(event))
	}

	return EventListResponse{
		Data: events,
		Meta: PageMeta{
			Page:  list.Page,
			Limit: list.Limit,
			Total: list.Total,
		},
	}
}
