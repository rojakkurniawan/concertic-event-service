package v1

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-product-service/internal/controller/restapi/middleware"
	"github.com/rojakkurniawan/concertic-product-service/internal/controller/restapi/v1/request"
	"github.com/rojakkurniawan/concertic-product-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-product-service/internal/entity"
)

// @Summary     Add product
// @Description Add a concert product owned by the authenticated organizer
// @ID          add-product
// @Tags        Organizer
// @Accept      json
// @Produce     json
// @Param       request body request.CreateProduct true "Product fields"
// @Success     201 {object} response.ProductResponse
// @Failure     400 {object} response.Error
// @Failure     401 {object} response.Error
// @Failure     403 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /organizer/products [post]
func (r *V1) createProduct(ctx *gin.Context) {
	identity, exists := middleware.GetIdentity(ctx)
	if !exists {
		errorResponse(ctx, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}

	var body request.CreateProduct
	if err := ctx.ShouldBindJSON(&body); err != nil {
		validationErrorResponse(ctx, body, err)
		return
	}

	product, err := r.p.Create(ctx.Request.Context(), identity.UserID, body.Title, body.Description, body.Venue, body.StartsAt)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRequest) {
			message := "invalid request"
			var invalid entity.InvalidRequestError
			if errors.As(err, &invalid) && invalid.Reason != "" {
				message = invalid.Reason
			}

			errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, message)
			return
		}

		r.l.Error(err, "v1.V1.createProduct: r.p.Create")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusCreated, response.NewProductResponse(product))
}

// @Summary     Get product by ID
// @Description Get a concert product from the public catalog
// @ID          get-product
// @Tags        Product
// @Produce     json
// @Param       productID path string true "Product ID"
// @Success     200 {object} response.ProductResponse
// @Failure     400 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Router      /products/{productID} [get]
func (r *V1) getProductByID(ctx *gin.Context) {
	productID := ctx.Param("productID")

	if err := uuid.Validate(productID); err != nil {
		errorResponse(ctx, http.StatusBadRequest, response.CodeInvalidRequest, "invalid product ID")
		return
	}

	product, err := r.p.GetByID(ctx.Request.Context(), productID)
	if err != nil {
		if errors.Is(err, entity.ErrProductNotFound) {
			errorResponse(ctx, http.StatusNotFound, response.CodeProductNotFound, "product not found")
			return
		}

		r.l.Error(err, "v1.V1.getProductByID: r.p.GetByID")
		errorResponse(ctx, http.StatusInternalServerError, response.CodeInternalError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, response.NewProductResponse(product))
}
