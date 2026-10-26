package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/pkg/jwt"
)

// @Summary     Add ticket
// @Description Add a ticket type that is not yet on sale to an event owned by the authenticated organizer
// @ID          add-ticket
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Param       request body request.CreateTicket true "Ticket fields"
// @Success     201 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets [post]
func (r *V1) createOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ok := organizerEventID(ctx)
	if !ok {
		return
	}

	var body request.CreateTicket
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	ticket, err := r.ticket.Create(ctx.Request.Context(), identity.UserID, eventID, entity.TicketCreate{
		Category:          body.Category,
		Name:              body.Name,
		Price:             body.Price,
		Stock:             body.Stock,
		IsBundle:          body.IsBundle,
		BundleAmount:      body.BundleAmount,
		MaxPerTransaction: body.MaxPerTransaction,
		ValidOn:           body.ValidOn,
		SaleStartsAt:      body.SaleStartsAt,
		SaleEndsAt:        body.SaleEndsAt,
	})
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.createOrganizerTicket: r.ticket.Create")
		return
	}

	ctx.JSON(http.StatusCreated, response.NewTicketResponse(ticket))
}

// @Summary     List organizer tickets
// @Description List ticket types on an event owned by the authenticated organizer
// @ID          list-organizer-tickets
// @Tags        Organizer
// @Produce     json
// @Param       eventID path string true "Event ID"
// @Param       page    query int    false "Page number"
// @Param       limit   query int    false "Page size"
// @Param       search  query string false "Search name or category"
// @Param       status  query string false "Filter by status"
// @Success     200 {object} response.TicketListResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets [get]
func (r *V1) listOrganizerTickets(ctx *gin.Context) {
	identity, eventID, ok := organizerEventID(ctx)
	if !ok {
		return
	}

	var query request.ListTickets
	if err := ctx.ShouldBindQuery(&query); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid query parameters")
		return
	}

	list, err := r.ticket.ListOwned(ctx.Request.Context(), identity.UserID, eventID, entity.TicketListQuery{
		Status: entity.TicketStatus(query.Status),
		Search: query.Search,
		Page:   query.Page,
		Limit:  query.Limit,
	})
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.listOrganizerTickets: r.ticket.ListOwned")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketListResponse(list))
}

// @Summary     Get organizer ticket
// @Description Get a ticket type on an event owned by the authenticated organizer
// @ID          get-organizer-ticket
// @Tags        Organizer
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID} [get]
func (r *V1) getOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	ticket, err := r.ticket.GetOwned(ctx.Request.Context(), identity.UserID, eventID, ticketID)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.getOrganizerTicket: r.ticket.GetOwned")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

// @Summary     Update organizer ticket
// @Description Update a ticket type that is not ended on an event owned by the authenticated organizer
// @ID          update-organizer-ticket
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Param       request  body request.UpdateTicket true "Ticket fields to update"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID} [patch]
func (r *V1) updateOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	var body request.UpdateTicket
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	ticket, err := r.ticket.Update(ctx.Request.Context(), identity.UserID, eventID, ticketID, entity.TicketUpdate{
		Category:          body.Category,
		Name:              body.Name,
		Price:             body.Price,
		Stock:             body.Stock,
		IsBundle:          body.IsBundle,
		BundleAmount:      body.BundleAmount,
		MaxPerTransaction: body.MaxPerTransaction,
		ValidOn:           body.ValidOn,
		SaleStartsAt:      body.SaleStartsAt,
		SaleEndsAt:        body.SaleEndsAt,
	})
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.updateOrganizerTicket: r.ticket.Update")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

// @Summary     Delete organizer ticket
// @Description Archive a ticket type on an event owned by the authenticated organizer
// @ID          delete-organizer-ticket
// @Tags        Organizer
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     204
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID} [delete]
func (r *V1) deleteOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	if err := r.ticket.Delete(ctx.Request.Context(), identity.UserID, eventID, ticketID); err != nil {
		r.handleTicketError(ctx, err, "v1.V1.deleteOrganizerTicket: r.ticket.Delete")
		return
	}

	ctx.Status(http.StatusNoContent)
}

// @Summary     Open ticket sale
// @Description Put a ticket type on sale. The event must be published and the sale window must be open
// @ID          open-organizer-ticket
// @Tags        Organizer
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID}/open [post]
func (r *V1) openOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	ticket, err := r.ticket.Open(ctx.Request.Context(), identity.UserID, eventID, ticketID)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.openOrganizerTicket: r.ticket.Open")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

// @Summary     Pause ticket sale
// @Description Pause a ticket type that is on sale
// @ID          pause-organizer-ticket
// @Tags        Organizer
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID}/pause [post]
func (r *V1) pauseOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	ticket, err := r.ticket.Pause(ctx.Request.Context(), identity.UserID, eventID, ticketID)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.pauseOrganizerTicket: r.ticket.Pause")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

// @Summary     End ticket sale
// @Description Close a ticket sale. Remaining stock is kept
// @ID          end-organizer-ticket
// @Tags        Organizer
// @Produce     json
// @Param       eventID  path string true "Event ID"
// @Param       ticketID path string true "Ticket ID"
// @Success     200 {object} response.TicketResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/events/{eventID}/tickets/{ticketID}/end [post]
func (r *V1) endOrganizerTicket(ctx *gin.Context) {
	identity, eventID, ticketID, ok := organizerTicketIDs(ctx)
	if !ok {
		return
	}

	ticket, err := r.ticket.End(ctx.Request.Context(), identity.UserID, eventID, ticketID)
	if err != nil {
		r.handleTicketError(ctx, err, "v1.V1.endOrganizerTicket: r.ticket.End")
		return
	}

	ctx.JSON(http.StatusOK, response.NewTicketResponse(ticket))
}

func organizerEventID(ctx *gin.Context) (jwt.Identity, string, bool) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return jwt.Identity{}, "", false
	}

	eventID, ok := pathID(ctx, "eventID", "invalid event ID")
	if !ok {
		return jwt.Identity{}, "", false
	}

	return identity, eventID, true
}

func organizerTicketIDs(ctx *gin.Context) (jwt.Identity, string, string, bool) {
	identity, eventID, ok := organizerEventID(ctx)
	if !ok {
		return jwt.Identity{}, "", "", false
	}

	ticketID, ok := pathID(ctx, "ticketID", "invalid ticket ID")
	if !ok {
		return jwt.Identity{}, "", "", false
	}

	return identity, eventID, ticketID, true
}
