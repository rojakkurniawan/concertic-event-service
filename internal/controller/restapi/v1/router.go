package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-product-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
	"github.com/rojakkurniawan/concertic-product-service/internal/repo"
	"github.com/rojakkurniawan/concertic-product-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-product-service/pkg/jwt"
	"github.com/rojakkurniawan/concertic-product-service/pkg/logger"
)

// NewRoutes registers public and protected version 1 routes.
func NewRoutes(apiV1Group *gin.RouterGroup, p usecase.Product, jwtManager *jwt.Manager, sessionRepo repo.SessionRepo, l logger.Interface) {
	r := &V1{
		p: p,
		l: l,
	}

	// Public catalog routes.
	publicProducts := apiV1Group.Group("/products")
	{
		publicProducts.GET("/:productID", r.getProductByID)
	}

	protected := apiV1Group.Group("", middleware.Auth(jwtManager, sessionRepo))
	organizerProducts := protected.Group("/organizer/products", middleware.RequireRoles(entity.RoleOrganizer))
	{
		organizerProducts.POST("", r.createProduct)
	}
}
