package v1

import (
	"github.com/rojakkurniawan/concertic-product-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-product-service/pkg/logger"
)

// V1 provides handlers for version 1 of the REST API.
type V1 struct {
	p usecase.Product
	l logger.Interface
}
