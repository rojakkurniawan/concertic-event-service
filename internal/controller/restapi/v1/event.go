package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

// @Summary     List events
// @Description List published concert events from the public catalog
// @ID          list-events
// @Tags        Event
// @Produce     json
// @Param       page   query int    false "Page number"
// @Param       limit  query int    false "Page size"
// @Param       search query string false "Search title, venue, or city"
// @Param       city   query string false "Filter by city"
// @Success     200 {object} response.EventListResponse
// @Failure     400 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /events [get]
func (r *V1) listEvents(ctx *gin.Context) {
	var query request.ListEvents
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.event.ListPublic(ctx.Request.Context(), entity.EventListQuery{
		Search: query.Search,
		City:   query.City,
		Page:   query.Page,
		Limit:  query.Limit,
	})
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.listEvents: r.event.ListPublic")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventListResponse(list))
}

// @Summary     Get event by ID
// @Description Get a published event, or an unpublished event when the caller owns it
// @ID          get-event
// @Tags        Event
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /events/{eventID} [get]
func (r *V1) getEventByID(ctx *gin.Context) {
	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	if identity, ok := middleware.GetIdentity(ctx); ok && entity.Role(identity.Role) == entity.RoleOrganizer {
		event, err := r.event.GetOwned(ctx.Request.Context(), identity.UserID, eventID)
		if err == nil {
			ctx.JSON(http.StatusOK, response.NewEventResponse(event))
			return
		}
		if !errors.Is(err, entity.ErrEventNotFound) {
			r.handleEventError(ctx, err, "v1.V1.getEventByID: r.event.GetOwned")
			return
		}
	}

	event, err := r.event.GetPublicByID(ctx.Request.Context(), eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.getEventByID: r.event.GetPublicByID")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}
