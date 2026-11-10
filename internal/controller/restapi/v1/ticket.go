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

// @Summary     List event tickets
// @Description List ticket types for an event in the public catalog
// @ID          list-event-tickets
// @Tags        Ticket
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Param       page    query int    false "Page number"
// @Param       limit   query int    false "Page size"
// @Param       search  query string false "Search name or category"
// @Param       status  query string false "Filter by status"
// @Success     200 {object} response.TicketListResponse
// @Failure     400 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /events/{eventID}/tickets [get]
func (r *V1) listEventTickets(ctx *gin.Context) {
	eventID, ok := pathID(ctx, "eventID", "invalid event ID")
	if !ok {
		return
	}

	var query request.ListTickets
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	queryFilter := entity.TicketListQuery{
		Status: entity.TicketStatus(query.Status),
		Search: query.Search,
		Page:   query.Page,
		Limit:  query.Limit,
	}
	if identity, ok := middleware.GetIdentity(ctx); ok && entity.Role(identity.Role) == entity.RoleOrganizer {
		list, err := r.ticket.ListOwned(ctx.Request.Context(), identity.UserID, eventID, queryFilter)
		if err == nil {
			ctx.JSON(http.StatusOK, response.NewTicketListResponse(list))
			return
		}
		if !errors.Is(err, entity.ErrEventNotFound) {
			r.handleTicketError(ctx, err, "v1.V1.listEventTickets: r.ticket.ListOwned")
			return
		}
	}

	list, err := r.ticket.ListPublic(ctx.Request.Context(), eventID, queryFilter)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.listEventTickets: r.ticket.ListPublic")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketListResponse(list))
}

// @Summary     Get event ticket
// @Description Get a ticket type for an event in the public catalog
// @ID          get-event-ticket
// @Tags        Ticket
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /events/{eventID}/tickets/{ticketID} [get]
func (r *V1) getEventTicket(ctx *gin.Context) {
	eventID, ok := pathID(ctx, "eventID", "invalid event ID")
	if !ok {
		return
	}

	ticketID, ok := pathID(ctx, "ticketID", "invalid ticket ID")
	if !ok {
		return
	}

	if identity, ok := middleware.GetIdentity(ctx); ok && entity.Role(identity.Role) == entity.RoleOrganizer {
		ticket, err := r.ticket.GetOwned(ctx.Request.Context(), identity.UserID, eventID, ticketID)
		if err == nil {
			ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
			return
		}
		if !errors.Is(err, entity.ErrEventNotFound) {
			r.handleTicketError(ctx, err, "v1.V1.getEventTicket: r.ticket.GetOwned")
			return
		}
	}

	ticket, err := r.ticket.GetPublic(ctx.Request.Context(), eventID, ticketID)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.getEventTicket: r.ticket.GetPublic")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

func pathID(ctx *gin.Context, name, message string) (string, bool) {
	id := ctx.Param(name)
	if err := uuid.Validate(id); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
		return "", false
	}

	return id, true
}
