package v1

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/rojakkurniawan/concertic-event-service/internal/controller/amqp/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
	"github.com/rojakkurniawan/concertic-event-service/pkg/rabbitmq/direct"
)

func decode(body []byte, dest any) error {
	if err := json.Unmarshal(body, dest); err != nil {
		return malformed(err)
	}

	return nil
}

func (r *V1) reservationError(orderID string, err error, operation string) (Reply, error) {
	var invalid entity.InvalidRequestError
	if errors.As(err, &invalid) {
		return Reply{
			RoutingKey: QueueRejected,
			Body:       response.NewRejected(orderID, invalid.Error()),
		}, nil
	}

	return Reply{}, fmt.Errorf("%s: %w", operation, err)
}

type malformedError struct {
	err error
}

func malformed(err error) error {
	return malformedError{err: err}
}

func (e malformedError) Error() string {
	return "malformed message: " + e.err.Error()
}

func (e malformedError) Unwrap() error {
	return direct.ErrMalformedMessage
}
