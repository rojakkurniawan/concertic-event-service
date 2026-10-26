package entity

import "time"

// EventStatus represents the publication state of an event.
type EventStatus string

const (
	// EventStatusDraft identifies an event that is not yet publicly visible.
	EventStatusDraft EventStatus = "draft"

	// EventStatusPublished identifies an event that is publicly visible.
	EventStatusPublished EventStatus = "published"

	// EventStatusCancelled identifies an event that is no longer available.
	EventStatusCancelled EventStatus = "cancelled"

	// EventStatusCompleted identifies an event that has finished.
	EventStatusCompleted EventStatus = "completed"
)

// Valid reports whether the status is supported by the application.
func (s EventStatus) Valid() bool {
	switch s {
	case EventStatusDraft, EventStatusPublished, EventStatusCancelled, EventStatusCompleted:
		return true
	default:
		return false
	}
}

// Event represents a concert event offered by an organizer.
type Event struct {
	ID          string      `json:"id"           examples:"550e8400-e29b-41d4-a716-446655440000"`
	OrganizerID string      `json:"organizer_id" examples:"550e8400-e29b-41d4-a716-446655440000"`
	Title       string      `json:"title"        examples:"Summer Night Live"`
	Description string      `json:"description"  examples:"An outdoor concert in Jakarta."`
	BannerURL   *string     `json:"banner_url"   examples:"https://cdn.example/banner.jpg"`
	Venue       string      `json:"venue"        examples:"Istora Senayan"`
	City        *string     `json:"city"         examples:"Jakarta"`
	Province    *string     `json:"province"     examples:"DKI Jakarta"`
	StartsAt    time.Time   `json:"starts_at"    examples:"2026-07-01T12:00:00Z"`
	EndsAt      *time.Time  `json:"ends_at"      examples:"2026-07-01T16:00:00Z"`
	Status      EventStatus `json:"status"       examples:"published"`
	CreatedAt   time.Time   `json:"created_at"   examples:"2026-01-01T00:00:00Z"`
	UpdatedAt   time.Time   `json:"updated_at"   examples:"2026-01-01T00:00:00Z"`
} // @name entity.Event

// AdmissionDates returns the inclusive UTC dates covered by the event.
// An event without an end time covers only its start date.
func (e Event) AdmissionDates() (time.Time, time.Time) {
	start := utcDate(e.StartsAt)
	end := start

	if e.EndsAt != nil {
		end = utcDate(*e.EndsAt)
	}

	return start, end
}

func utcDate(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

// EventCreate contains fields required to create a draft event.
type EventCreate struct {
	Title       string
	Description string
	BannerURL   *string
	Venue       string
	City        *string
	Province    *string
	StartsAt    time.Time
	EndsAt      *time.Time
}

// EventUpdate contains optional fields for updating an event.
type EventUpdate struct {
	Title       *string
	Description *string
	BannerURL   *string
	Venue       *string
	City        *string
	Province    *string
	StartsAt    *time.Time
	EndsAt      *time.Time
}

// HasChanges reports whether the update contains at least one field.
func (u EventUpdate) HasChanges() bool {
	return u.Title != nil ||
		u.Description != nil ||
		u.BannerURL != nil ||
		u.Venue != nil ||
		u.City != nil ||
		u.Province != nil ||
		u.StartsAt != nil ||
		u.EndsAt != nil
}

// EventListQuery contains pagination and filter options for event collections.
type EventListQuery struct {
	OrganizerID string
	Status      EventStatus
	Search      string
	City        string
	Page        int
	Limit       int
}

// EventList contains a paginated collection of events.
type EventList struct {
	Items []Event
	Page  int
	Limit int
	Total int64
}
