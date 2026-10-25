package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/internal/repo"
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-event-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-event-service/pkg/logger"
)

// NewRoutes registers public and protected version 1 routes.
func NewRoutes(apiV1Group *gin.RouterGroup, event usecase.Event, ticket usecase.Ticket, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, l logger.Interface) {
	r := &V1{
		event:  event,
		ticket: ticket,
		l:      l,
	}

	publicEvents := apiV1Group.Group("/events")
	{
		publicEvents.GET("", r.listEvents)
		publicEvents.GET("/:eventID", r.getEventByID)
		publicEvents.GET("/:eventID/tickets", r.listEventTickets)
		publicEvents.GET("/:eventID/tickets/:ticketID", r.getEventTicket)
	}

	protected := apiV1Group.Group("", middleware.Auth(jwtManager, sessionRepo))
	organizerEvents := protected.Group("/organizer/events", middleware.RequireRoles(entity.RoleOrganizer))
	{
		organizerEvents.POST("", r.createEvent)
		organizerEvents.GET("", r.listOrganizerEvents)
		organizerEvents.GET("/:eventID", r.getOrganizerEvent)
		organizerEvents.PATCH("/:eventID", r.updateOrganizerEvent)
		organizerEvents.DELETE("/:eventID", r.deleteOrganizerEvent)
		organizerEvents.POST("/:eventID/publish", r.publishOrganizerEvent)
		organizerEvents.POST("/:eventID/unpublish", r.unpublishOrganizerEvent)
		organizerEvents.POST("/:eventID/cancel", r.cancelOrganizerEvent)
		organizerEvents.POST("/:eventID/complete", r.completeOrganizerEvent)
		organizerEvents.POST("/:eventID/tickets", r.createOrganizerTicket)
		organizerEvents.GET("/:eventID/tickets", r.listOrganizerTickets)
		organizerEvents.GET("/:eventID/tickets/:ticketID", r.getOrganizerTicket)
		organizerEvents.PATCH("/:eventID/tickets/:ticketID", r.updateOrganizerTicket)
		organizerEvents.DELETE("/:eventID/tickets/:ticketID", r.deleteOrganizerTicket)
		organizerEvents.POST("/:eventID/tickets/:ticketID/open", r.openOrganizerTicket)
		organizerEvents.POST("/:eventID/tickets/:ticketID/pause", r.pauseOrganizerTicket)
		organizerEvents.POST("/:eventID/tickets/:ticketID/end", r.endOrganizerTicket)
	}
}
