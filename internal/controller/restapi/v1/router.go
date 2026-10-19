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
func NewRoutes(apiV1Group *gin.RouterGroup, event usecase.Event, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, l logger.Interface) {
	r := &V1{
		event: event,
		l:     l,
	}

	publicEvents := apiV1Group.Group("/events")
	{
		publicEvents.GET("", r.listEvents)
		publicEvents.GET("/:eventID", r.getEventByID)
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
	}
}
