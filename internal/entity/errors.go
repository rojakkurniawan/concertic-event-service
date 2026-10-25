package entity

import "errors"

var (
	// ErrInvalidRequest indicates that the request does not contain a usable change.
	ErrInvalidRequest = errors.New("invalid request")

	// ErrEventNotFound indicates that the requested event does not exist.
	ErrEventNotFound = errors.New("event not found")

	// ErrTicketNotFound indicates that the requested ticket does not exist.
	ErrTicketNotFound = errors.New("ticket not found")
)

// InvalidRequestError is an ErrInvalidRequest with a client-safe reason.
type InvalidRequestError struct {
	Reason string
}

func (e InvalidRequestError) Error() string {
	if e.Reason == "" {
		return ErrInvalidRequest.Error()
	}

	return e.Reason
}

func (e InvalidRequestError) Unwrap() error {
	return ErrInvalidRequest
}

// InvalidRequest returns an ErrInvalidRequest annotated with a client-safe reason.
func InvalidRequest(reason string) error {
	return InvalidRequestError{Reason: reason}
}
