package v1

import "github.com/rojakkurniawan/concertic-event-service/internal/usecase"

// V1 provides handlers for version 1 of the stock queues.
type V1 struct {
	reservations usecase.Reservation
}
