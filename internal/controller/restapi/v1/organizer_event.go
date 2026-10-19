package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

// @Summary     Add event
// @Description Add a draft concert event owned by the authenticated organizer
// @ID          add-event
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       request body request.CreateEvent true "Event fields"
// @Success     201 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events [post]
func (r *V1) createEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.CreateEvent
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	event, err := r.event.Create(ctx.Request.Context(), identity.UserID, entity.EventCreate{
		Title:       body.Title,
		Description: body.Description,
		BannerURL:   body.BannerURL,
		Venue:       body.Venue,
		City:        body.City,
		Province:    body.Province,
		StartsAt:    body.StartsAt,
		EndsAt:      body.EndsAt,
	})
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.createEvent: r.event.Create")
		return
	}

	ctx.JSON(http.StatusCreated, response.NewEventResponse(event))
}

// @Summary     List organizer events
// @Description List concert events owned by the authenticated organizer
// @ID          list-organizer-events
// @Tags        Organizer
// @Produce     json
// @Param       page   query int    false "Page number"
// @Param       limit  query int    false "Page size"
// @Param       search query string false "Search title, venue, or city"
// @Param       city   query string false "Filter by city"
// @Param       status query string false "Filter by status"
// @Success     200 {object} response.EventListResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events [get]
func (r *V1) listOrganizerEvents(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var query request.ListEvents
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.event.ListOwned(ctx.Request.Context(), identity.UserID, entity.EventListQuery{
		Status: entity.EventStatus(query.Status),
		Search: query.Search,
		City:   query.City,
		Page:   query.Page,
		Limit:  query.Limit,
	})
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.listOrganizerEvents: r.event.ListOwned")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventListResponse(list))
}

// @Summary     Get organizer event
// @Description Get a concert event owned by the authenticated organizer
// @ID          get-organizer-event
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID} [get]
func (r *V1) getOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	event, err := r.event.GetOwned(ctx.Request.Context(), identity.UserID, eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.getOrganizerEvent: r.event.GetOwned")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}

// @Summary     Update organizer event
// @Description Update a draft or published concert event owned by the authenticated organizer
// @ID          update-organizer-event
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Param       request body request.UpdateEvent true "Event fields to update"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID} [patch]
func (r *V1) updateOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	var body request.UpdateEvent
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	event, err := r.event.Update(ctx.Request.Context(), identity.UserID, eventID, entity.EventUpdate{
		Title:       body.Title,
		Description: body.Description,
		BannerURL:   body.BannerURL,
		Venue:       body.Venue,
		City:        body.City,
		Province:    body.Province,
		StartsAt:    body.StartsAt,
		EndsAt:      body.EndsAt,
	})
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.updateOrganizerEvent: r.event.Update")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}

// @Summary     Delete organizer event
// @Description Archive a concert event owned by the authenticated organizer
// @ID          delete-organizer-event
// @Tags        Organizer
// @Param       eventID path string true "Event ID"
// @Success     204
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID} [delete]
func (r *V1) deleteOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	if err := r.event.Delete(ctx.Request.Context(), identity.UserID, eventID); err != nil {
		r.handleEventError(ctx, err, "v1.V1.deleteOrganizerEvent: r.event.Delete")
		return
	}

	ctx.Status(http.StatusNoContent)
}

// @Summary     Publish organizer event
// @Description Publish a draft concert event to the public catalog
// @ID          publish-organizer-event
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/publish [post]
func (r *V1) publishOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	event, err := r.event.Publish(ctx.Request.Context(), identity.UserID, eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.publishOrganizerEvent: r.event.Publish")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}

// @Summary     Unpublish organizer event
// @Description Return a published concert event to draft
// @ID          unpublish-organizer-event
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/unpublish [post]
func (r *V1) unpublishOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	event, err := r.event.Unpublish(ctx.Request.Context(), identity.UserID, eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.unpublishOrganizerEvent: r.event.Unpublish")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}

// @Summary     Cancel organizer event
// @Description Cancel a concert event owned by the authenticated organizer
// @ID          cancel-organizer-event
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/cancel [post]
func (r *V1) cancelOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	event, err := r.event.Cancel(ctx.Request.Context(), identity.UserID, eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.cancelOrganizerEvent: r.event.Cancel")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}

// @Summary     Complete organizer event
// @Description Mark a published concert event as completed
// @ID          complete-organizer-event
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Success     200 {object} response.EventResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/complete [post]
func (r *V1) completeOrganizerEvent(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	eventID := ctx.Param("eventID")
	if err := uuid.Validate(eventID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid event ID")
		return
	}

	event, err := r.event.Complete(ctx.Request.Context(), identity.UserID, eventID)
	if err != nil {
		r.handleEventError(ctx, err, "v1.V1.completeOrganizerEvent: r.event.Complete")
		return
	}

	ctx.JSON(http.StatusOK, response.NewEventResponse(event))
}
