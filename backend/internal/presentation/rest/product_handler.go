package rest

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	productApp "github.com/yourorg/autoparts-platform/backend/internal/application/product"
	"github.com/yourorg/autoparts-platform/backend/internal/domain/product"
	pkgerrors "github.com/yourorg/autoparts-platform/backend/pkg/errors"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

// ProductHandler handles product HTTP requests
type ProductHandler struct {
	service *productApp.Service
	log     *logger.Logger
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler(service *productApp.Service, log *logger.Logger) *ProductHandler {
	return &ProductHandler{
		service: service,
		log:     log,
	}
}

// RegisterProductRoutes registers product routes
func RegisterProductRoutes(router *gin.RouterGroup, service *productApp.Service, log *logger.Logger) {
	handler := NewProductHandler(service, log)

	products := router.Group("/products")
	{
		products.GET("", handler.ListProducts)
		products.GET("/:id", handler.GetProduct)
		products.POST("", handler.CreateProduct)
		products.PUT("/:id", handler.UpdateProduct)
		products.DELETE("/:id", handler.DeleteProduct)
		products.POST("/:id/discount", handler.ApplyDiscount)
		products.DELETE("/:id/discount", handler.RemoveDiscount)
	}
}

// ListProducts godoc
// @Summary      List products
// @Description  Get a paginated list of products
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        brand_id    query     string  false  "Filter by brand ID"
// @Param        category_id query     string  false  "Filter by category ID"
// @Param        search      query     string  false  "Search by name or SKU"
// @Param        is_active   query     bool    false  "Filter by active status"
// @Param        is_published query    bool    false  "Filter by published status"
// @Param        in_stock    query     bool    false  "Filter by stock availability"
// @Param        min_price   query     number  false  "Minimum price"
// @Param        max_price   query     number  false  "Maximum price"
// @Param        page        query     int     false  "Page number" default(1)
// @Param        per_page    query     int     false  "Items per page" default(20)
// @Param        sort_by     query     string  false  "Sort field" Enums(price, created_at, name, popularity)
// @Param        sort_order  query     string  false  "Sort order" Enums(asc, desc)
// @Success      200  {object}  productApp.ProductListResponse
// @Router       /products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	// Parse filters
	filter := product.ProductFilter{}

	if brandID := c.Query("brand_id"); brandID != "" {
		id, err := uuid.Parse(brandID)
		if err == nil {
			filter.BrandID = &id
		}
	}

	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filter.CategoryID = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = search
	}

	if isActive := c.Query("is_active"); isActive != "" {
		active := isActive == "true"
		filter.IsActive = &active
	}

	if isPublished := c.Query("is_published"); isPublished != "" {
		published := isPublished == "true"
		filter.IsPublished = &published
	}

	if inStock := c.Query("in_stock"); inStock != "" {
		stock := inStock == "true"
		filter.InStock = &stock
	}

	if minPrice := c.Query("min_price"); minPrice != "" {
		if price, err := decimal.NewFromString(minPrice); err == nil {
			filter.MinPrice = &price
		}
	}

	if maxPrice := c.Query("max_price"); maxPrice != "" {
		if price, err := decimal.NewFromString(maxPrice); err == nil {
			filter.MaxPrice = &price
		}
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter.Limit = perPage
	filter.Offset = (page - 1) * perPage

	// Sorting
	filter.SortBy = c.DefaultQuery("sort_by", "created_at")
	filter.SortOrder = c.DefaultQuery("sort_order", "desc")

	// Call service
	result, err := h.service.ListProducts(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetProduct godoc
// @Summary      Get product
// @Description  Get product by ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  productApp.ProductResponse
// @Failure      404  {object}  pkgerrors.ErrorResponse
// @Router       /products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.BadRequest("invalid product ID"),
		))
		return
	}

	result, err := h.service.GetProduct(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// CreateProduct godoc
// @Summary      Create product
// @Description  Create a new product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        product  body      productApp.CreateProductRequest  true  "Product data"
// @Success      201      {object}  productApp.ProductResponse
// @Failure      400      {object}  pkgerrors.ErrorResponse
// @Router       /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req productApp.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.Validation("invalid request body"),
		))
		return
	}

	result, err := h.service.CreateProduct(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, result)
}

// UpdateProduct godoc
// @Summary      Update product
// @Description  Update an existing product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id       path      string                           true  "Product ID"
// @Param        product  body      productApp.UpdateProductRequest  true  "Product data"
// @Success      200      {object}  productApp.ProductResponse
// @Failure      400      {object}  pkgerrors.ErrorResponse
// @Failure      404      {object}  pkgerrors.ErrorResponse
// @Router       /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.BadRequest("invalid product ID"),
		))
		return
	}

	var req productApp.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.Validation("invalid request body"),
		))
		return
	}

	result, err := h.service.UpdateProduct(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// DeleteProduct godoc
// @Summary      Delete product
// @Description  Delete a product by ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      204  "No Content"
// @Failure      404  {object}  pkgerrors.ErrorResponse
// @Router       /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.BadRequest("invalid product ID"),
		))
		return
	}

	if err := h.service.DeleteProduct(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ApplyDiscount godoc
// @Summary      Apply discount
// @Description  Apply a discount percentage to a product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id          path      string  true  "Product ID"
// @Param        percentage  body      object  true  "Discount percentage"
// @Success      200         {object}  productApp.ProductResponse
// @Failure      400         {object}  pkgerrors.ErrorResponse
// @Router       /products/{id}/discount [post]
func (h *ProductHandler) ApplyDiscount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.BadRequest("invalid product ID"),
		))
		return
	}

	var req struct {
		Percentage int `json:"percentage" binding:"required,min=1,max=100"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.Validation("invalid discount percentage"),
		))
		return
	}

	result, err := h.service.ApplyDiscount(c.Request.Context(), id, req.Percentage)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// RemoveDiscount godoc
// @Summary      Remove discount
// @Description  Remove discount from a product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  productApp.ProductResponse
// @Failure      404  {object}  pkgerrors.ErrorResponse
// @Router       /products/{id}/discount [delete]
func (h *ProductHandler) RemoveDiscount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, pkgerrors.ToErrorResponse(
			pkgerrors.BadRequest("invalid product ID"),
		))
		return
	}

	result, err := h.service.RemoveDiscount(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// handleError handles errors and returns appropriate HTTP response
func (h *ProductHandler) handleError(c *gin.Context, err error) {
	statusCode := pkgerrors.GetStatusCode(err)
	response := pkgerrors.ToErrorResponse(err)

	c.JSON(statusCode, response)
}