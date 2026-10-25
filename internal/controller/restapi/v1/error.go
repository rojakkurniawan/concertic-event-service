package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-event-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-event-service/internal/entity"
)

func errorResponse(ctx *gin.Context, statusCode int, code, message string) {
	ctx.AbortWithStatusJSON(statusCode, response.NewError(code, message))
}

func (r *V1) handleEventError(ctx *gin.Context, err error, operation string) {
	if errors.Is(err, entity.ErrEventNotFound) {
		errorResponse(ctx, http.StatusNotFound, response.CodeEventNotFound, "event not found")
		return
	}

	if errors.Is(err, entity.ErrInvalidRequest) {
		message := "invalid request"
		var invalid entity.InvalidRequestError
		if errors.As(err, &invalid) && invalid.Reason != "" {
			message = invalid.Reason
		}

		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
		return
	}

	r.l.Error(err, operation)
	errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
}

func (r *V1) handleTicketError(ctx *gin.Context, err error, operation string) {
	if errors.Is(err, entity.ErrTicketNotFound) {
		errorResponse(ctx, http.StatusNotFound, response.CodeTicketNotFound, "ticket not found")
		return
	}

	if errors.Is(err, entity.ErrEventNotFound) {
		errorResponse(ctx, http.StatusNotFound, response.CodeEventNotFound, "event not found")
		return
	}

	if errors.Is(err, entity.ErrInvalidRequest) {
		message := "invalid request"
		var invalid entity.InvalidRequestError
		if errors.As(err, &invalid) && invalid.Reason != "" {
			message = invalid.Reason
		}

		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
		return
	}

	r.l.Error(err, operation)
	errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
}
