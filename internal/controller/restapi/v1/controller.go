package v1

import (
	"github.com/rojakkurniawan/concertic-event-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-event-service/pkg/logger"
)

// V1 provides handlers for version 1 of the REST API.
type V1 struct {
	event  usecase.Event
	ticket usecase.Ticket
	l      logger.Interface
}
