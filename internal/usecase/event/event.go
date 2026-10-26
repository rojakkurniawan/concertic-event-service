package event

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
)

const (
	_minTitle       = 2
	_maxTitle       = 200
	_maxDescription = 5000
	_minVenue       = 2
	_maxVenue       = 200
	_maxCity        = 100
	_maxProvince    = 100
	_maxBannerURL   = 2048
	_defaultPage    = 1
	_defaultLimit   = 20
	_maxLimit       = 100
)

// UseCase implements event operations.
type UseCase struct {
	events  repo.EventRepo
	tickets repo.TicketRepo
}

// New creates an event use case.
func New(events repo.EventRepo, tickets repo.TicketRepo) usecase.Event {
	return &UseCase{events: events, tickets: tickets}
}

// Create validates and persists a new draft event owned by an organizer.
func (uc *UseCase) Create(ctx context.Context, organizerID string, input entity.EventCreate) (entity.Event, error) {
	organizerID = strings.TrimSpace(organizerID)
	if organizerID == "" {
		return entity.Event{}, entity.InvalidRequest("organizer ID is required")
	}

	title, err := requiredText("title", input.Title, _minTitle, _maxTitle)
	if err != nil {
		return entity.Event{}, err
	}

	venue, err := requiredText("venue", input.Venue, _minVenue, _maxVenue)
	if err != nil {
		return entity.Event{}, err
	}

	description, err := optionalText("description", input.Description, _maxDescription)
	if err != nil {
		return entity.Event{}, err
	}

	bannerURL, err := optionalBannerURL(input.BannerURL)
	if err != nil {
		return entity.Event{}, err
	}

	city, err := optionalPointer("city", input.City, _maxCity)
	if err != nil {
		return entity.Event{}, err
	}

	province, err := optionalPointer("province", input.Province, _maxProvince)
	if err != nil {
		return entity.Event{}, err
	}

	startsAt := input.StartsAt.UTC()
	if !startsAt.After(time.Now().UTC()) {
		return entity.Event{}, entity.InvalidRequest("starts_at must be in the future")
	}

	endsAt, err := normalizeEndsAt(input.EndsAt, startsAt)
	if err != nil {
		return entity.Event{}, err
	}

	now := time.Now().UTC()
	event := entity.Event{
		ID:          uuid.New().String(),
		OrganizerID: organizerID,
		Title:       title,
		Description: description,
		BannerURL:   bannerURL,
		Venue:       venue,
		City:        city,
		Province:    province,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		Status:      entity.EventStatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.events.Store(ctx, &event); err != nil {
		return entity.Event{}, fmt.Errorf("event.UseCase.Create: uc.events.Store: %w", err)
	}

	return event, nil
}

// GetPublicByID returns a catalog event. Drafts are treated as missing.
func (uc *UseCase) GetPublicByID(ctx context.Context, eventID string) (entity.Event, error) {
	event, err := uc.events.GetByID(ctx, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.GetPublicByID: uc.events.GetByID: %w", err)
	}

	if event.Status == entity.EventStatusDraft {
		return entity.Event{}, entity.ErrEventNotFound
	}

	return event, nil
}

// ListPublic returns published events for the public catalog.
func (uc *UseCase) ListPublic(ctx context.Context, query entity.EventListQuery) (entity.EventList, error) {
	query.OrganizerID = ""
	query.Status = entity.EventStatusPublished

	return uc.list(ctx, query, true)
}

// GetOwned returns an event owned by the organizer.
func (uc *UseCase) GetOwned(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.GetOwned: %w", err)
	}

	return event, nil
}

// ListOwned returns events owned by the organizer.
func (uc *UseCase) ListOwned(ctx context.Context, organizerID string, query entity.EventListQuery) (entity.EventList, error) {
	organizerID = strings.TrimSpace(organizerID)
	if organizerID == "" {
		return entity.EventList{}, entity.InvalidRequest("organizer ID is required")
	}

	if query.Status != "" && !query.Status.Valid() {
		return entity.EventList{}, entity.InvalidRequest("status is invalid")
	}

	query.OrganizerID = organizerID

	return uc.list(ctx, query, false)
}

// Update applies field changes to an owned draft or published event.
func (uc *UseCase) Update(ctx context.Context, organizerID, eventID string, update entity.EventUpdate) (entity.Event, error) {
	if !update.HasChanges() {
		return entity.Event{}, entity.InvalidRequest("at least one field is required")
	}

	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Update: %w", err)
	}

	if event.Status == entity.EventStatusCancelled || event.Status == entity.EventStatusCompleted {
		return entity.Event{}, entity.InvalidRequest("cancelled or completed events cannot be updated")
	}

	if err := applyUpdate(&event, update); err != nil {
		return entity.Event{}, err
	}

	start, end := event.AdmissionDates()
	outside, err := uc.tickets.CountValidOnOutside(ctx, event.ID, start, end)
	if err != nil {
		return entity.Event{}, fmt.Errorf("event.UseCase.Update: uc.tickets.CountValidOnOutside: %w", err)
	}

	if outside > 0 {
		return entity.Event{}, entity.InvalidRequest("event dates must include every ticket valid_on")
	}

	event.UpdatedAt = time.Now().UTC()

	if err := uc.events.Update(ctx, &event); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Update: uc.events.Update: %w", err)
	}

	return event, nil
}

// Publish makes a draft event visible in the public catalog.
func (uc *UseCase) Publish(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Publish: %w", err)
	}

	if event.Status != entity.EventStatusDraft {
		return entity.Event{}, entity.InvalidRequest("only draft events can be published")
	}

	if !event.StartsAt.After(time.Now().UTC()) {
		return entity.Event{}, entity.InvalidRequest("starts_at must be in the future")
	}

	if event.EndsAt == nil {
		return entity.Event{}, entity.InvalidRequest("ends_at is required to publish an event")
	}

	if !event.EndsAt.After(event.StartsAt) {
		return entity.Event{}, entity.InvalidRequest("ends_at must be after starts_at")
	}

	event.Status = entity.EventStatusPublished
	event.UpdatedAt = time.Now().UTC()

	if err := uc.events.Update(ctx, &event); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Publish: uc.events.Update: %w", err)
	}

	return event, nil
}

// Unpublish hides a published event from the public catalog by returning it to draft.
func (uc *UseCase) Unpublish(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Unpublish: %w", err)
	}

	if event.Status != entity.EventStatusPublished {
		return entity.Event{}, entity.InvalidRequest("only published events can be unpublished")
	}

	now := time.Now().UTC()
	if err := uc.tickets.PauseOnSaleByEventID(ctx, event.ID, now); err != nil {
		return entity.Event{}, fmt.Errorf("event.UseCase.Unpublish: uc.tickets.PauseOnSaleByEventID: %w", err)
	}

	event.Status = entity.EventStatusDraft
	event.UpdatedAt = now

	if err := uc.events.Update(ctx, &event); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Unpublish: uc.events.Update: %w", err)
	}

	return event, nil
}

// Cancel marks an event as cancelled.
func (uc *UseCase) Cancel(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Cancel: %w", err)
	}

	switch event.Status {
	case entity.EventStatusCancelled:
	case entity.EventStatusCompleted:
		return entity.Event{}, entity.InvalidRequest("completed events cannot be cancelled")
	default:
		event.Status = entity.EventStatusCancelled
		event.UpdatedAt = time.Now().UTC()

		if err := uc.events.Update(ctx, &event); err != nil {
			if errors.Is(err, entity.ErrEventNotFound) {
				return entity.Event{}, entity.ErrEventNotFound
			}

			return entity.Event{}, fmt.Errorf("event.UseCase.Cancel: uc.events.Update: %w", err)
		}
	}

	if err := uc.tickets.EndByEventID(ctx, event.ID, time.Now().UTC()); err != nil {
		return entity.Event{}, fmt.Errorf("event.UseCase.Cancel: uc.tickets.EndByEventID: %w", err)
	}

	return event, nil
}

// Complete marks a published event as finished.
func (uc *UseCase) Complete(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Complete: %w", err)
	}

	if event.Status == entity.EventStatusCompleted {
		if err := uc.tickets.EndByEventID(ctx, event.ID, time.Now().UTC()); err != nil {
			return entity.Event{}, fmt.Errorf("event.UseCase.Complete: uc.tickets.EndByEventID: %w", err)
		}

		return event, nil
	}

	if event.Status != entity.EventStatusPublished {
		return entity.Event{}, entity.InvalidRequest("only published events can be completed")
	}

	if event.EndsAt == nil {
		return entity.Event{}, entity.InvalidRequest("ends_at is required to complete an event")
	}

	now := time.Now().UTC()
	if now.Before(event.EndsAt.UTC()) {
		return entity.Event{}, entity.InvalidRequest("event cannot be completed before ends_at")
	}

	event.Status = entity.EventStatusCompleted
	event.UpdatedAt = now

	if err := uc.events.Update(ctx, &event); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("event.UseCase.Complete: uc.events.Update: %w", err)
	}

	if err := uc.tickets.EndByEventID(ctx, event.ID, now); err != nil {
		return entity.Event{}, fmt.Errorf("event.UseCase.Complete: uc.tickets.EndByEventID: %w", err)
	}

	return event, nil
}

// Delete archives an event owned by the organizer.
func (uc *UseCase) Delete(ctx context.Context, organizerID, eventID string) error {
	event, err := uc.getOwned(ctx, organizerID, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.ErrEventNotFound
		}

		return fmt.Errorf("event.UseCase.Delete: %w", err)
	}

	if err := uc.events.SoftDelete(ctx, event.ID, time.Now().UTC()); err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.ErrEventNotFound
		}

		return fmt.Errorf("event.UseCase.Delete: uc.events.SoftDelete: %w", err)
	}

	return nil
}

func (uc *UseCase) getOwned(ctx context.Context, organizerID, eventID string) (entity.Event, error) {
	organizerID = strings.TrimSpace(organizerID)
	if organizerID == "" {
		return entity.Event{}, entity.InvalidRequest("organizer ID is required")
	}

	event, err := uc.events.GetByID(ctx, eventID)
	if err != nil {
		if errors.Is(err, entity.ErrEventNotFound) {
			return entity.Event{}, entity.ErrEventNotFound
		}

		return entity.Event{}, fmt.Errorf("uc.events.GetByID: %w", err)
	}

	if event.OrganizerID != organizerID {
		return entity.Event{}, entity.ErrEventNotFound
	}

	return event, nil
}

func (uc *UseCase) list(ctx context.Context, query entity.EventListQuery, upcomingFirst bool) (entity.EventList, error) {
	page, limit := normalizePage(query.Page, query.Limit)
	offset := uint64((page - 1) * limit)

	items, total, err := uc.events.List(ctx, repo.EventListQuery{
		OrganizerID:   strings.TrimSpace(query.OrganizerID),
		Status:        query.Status,
		Search:        strings.TrimSpace(query.Search),
		City:          strings.TrimSpace(query.City),
		Limit:         uint64(limit),
		Offset:        offset,
		UpcomingFirst: upcomingFirst,
	})
	if err != nil {
		return entity.EventList{}, fmt.Errorf("event.UseCase.list: uc.events.List: %w", err)
	}

	if items == nil {
		items = []entity.Event{}
	}

	return entity.EventList{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func applyUpdate(event *entity.Event, update entity.EventUpdate) error {
	if update.Title != nil {
		title, err := requiredText("title", *update.Title, _minTitle, _maxTitle)
		if err != nil {
			return err
		}

		event.Title = title
	}

	if update.Description != nil {
		description, err := optionalText("description", *update.Description, _maxDescription)
		if err != nil {
			return err
		}

		event.Description = description
	}

	if update.BannerURL != nil {
		bannerURL, err := optionalBannerURL(update.BannerURL)
		if err != nil {
			return err
		}

		event.BannerURL = bannerURL
	}

	if update.Venue != nil {
		venue, err := requiredText("venue", *update.Venue, _minVenue, _maxVenue)
		if err != nil {
			return err
		}

		event.Venue = venue
	}

	if update.City != nil {
		city, err := optionalPointer("city", update.City, _maxCity)
		if err != nil {
			return err
		}

		event.City = city
	}

	if update.Province != nil {
		province, err := optionalPointer("province", update.Province, _maxProvince)
		if err != nil {
			return err
		}

		event.Province = province
	}

	startsAt := event.StartsAt
	if update.StartsAt != nil {
		startsAt = update.StartsAt.UTC()
		if !startsAt.After(time.Now().UTC()) {
			return entity.InvalidRequest("starts_at must be in the future")
		}

		event.StartsAt = startsAt
	}

	endsAt := event.EndsAt
	if update.EndsAt != nil {
		endsAt = update.EndsAt
	}

	if event.Status == entity.EventStatusPublished && endsAt == nil {
		return entity.InvalidRequest("ends_at is required for a published event")
	}

	endsAt, err := normalizeEndsAt(endsAt, event.StartsAt)
	if err != nil {
		return err
	}

	event.EndsAt = endsAt

	return nil
}

func requiredText(field, value string, minLen, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", entity.InvalidRequest(field + " is required")
	}

	if len(value) < minLen {
		return "", entity.InvalidRequest(fmt.Sprintf("%s must contain at least %d characters", field, minLen))
	}

	if len(value) > maxLen {
		return "", entity.InvalidRequest(fmt.Sprintf("%s must contain at most %d characters", field, maxLen))
	}

	return value, nil
}

func optionalText(field, value string, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > maxLen {
		return "", entity.InvalidRequest(fmt.Sprintf("%s must contain at most %d characters", field, maxLen))
	}

	return value, nil
}

func optionalPointer(field string, value *string, maxLen int) (*string, error) {
	if value == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}

	if len(trimmed) > maxLen {
		return nil, entity.InvalidRequest(fmt.Sprintf("%s must contain at most %d characters", field, maxLen))
	}

	return &trimmed, nil
}

func optionalBannerURL(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}

	if len(trimmed) > _maxBannerURL {
		return nil, entity.InvalidRequest("banner_url must contain at most 2048 characters")
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, entity.InvalidRequest("banner_url must be a valid http or https URL")
	}

	return &trimmed, nil
}

func normalizeEndsAt(endsAt *time.Time, startsAt time.Time) (*time.Time, error) {
	if endsAt == nil {
		return nil, nil
	}

	value := endsAt.UTC()
	if !value.After(startsAt) {
		return nil, entity.InvalidRequest("ends_at must be after starts_at")
	}

	return &value, nil
}

func normalizePage(page, limit int) (int, int) {
	if page < _defaultPage {
		page = _defaultPage
	}

	if limit <= 0 {
		limit = _defaultLimit
	}

	if limit > _maxLimit {
		limit = _maxLimit
	}

	return page, limit
}
