package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-product-service/internal/controller/restapi/v1/response"
)

func errorResponse(ctx *gin.Context, statusCode int, code, message string) {
	ctx.AbortWithStatusJSON(statusCode, response.NewError(code, message))
}
