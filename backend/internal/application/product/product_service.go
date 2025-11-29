package product

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/yourorg/autoparts-platform/backend/internal/domain/product"
	pkgerrors "github.com/yourorg/autoparts-platform/backend/pkg/errors"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

// Service handles product business logic
type Service struct {
	repo product.Repository
	log  *logger.Logger
}

// NewService creates a new product service
func NewService(repo product.Repository, log *logger.Logger) *Service {
	return &Service{
		repo: repo,
		log:  log,
	}
}

// ============================================================================
// DTOs (Data Transfer Objects)
// ============================================================================

// CreateProductRequest represents a request to create a product
type CreateProductRequest struct {
	SKU              string                     `json:"sku" validate:"required"`
	BrandID          *uuid.UUID                 `json:"brand_id"`
	CategoryID       *uuid.UUID                 `json:"category_id"`
	Name             map[string]string          `json:"name" validate:"required"`
	Description      map[string]string          `json:"description"`
	ShortDescription map[string]string          `json:"short_description"`
	Specifications   map[string]interface{}     `json:"specifications"`
	Price            float64                    `json:"price" validate:"required,gt=0"`
	Cost             *float64                   `json:"cost"`
	Weight           *float64                   `json:"weight"`
	Images           []string                   `json:"images"`
	MetaTitle        map[string]string          `json:"meta_title"`
	MetaDescription  map[string]string          `json:"meta_description"`
	MetaKeywords     []string                   `json:"meta_keywords"`
}

// UpdateProductRequest represents a request to update a product
type UpdateProductRequest struct {
	BrandID          *uuid.UUID                 `json:"brand_id"`
	CategoryID       *uuid.UUID                 `json:"category_id"`
	Name             map[string]string          `json:"name"`
	Description      map[string]string          `json:"description"`
	ShortDescription map[string]string          `json:"short_description"`
	Specifications   map[string]interface{}     `json:"specifications"`
	Price            *float64                   `json:"price" validate:"omitempty,gt=0"`
	Cost             *float64                   `json:"cost"`
	Weight           *float64                   `json:"weight"`
	Images           []string                   `json:"images"`
	MetaTitle        map[string]string          `json:"meta_title"`
	MetaDescription  map[string]string          `json:"meta_description"`
	MetaKeywords     []string                   `json:"meta_keywords"`
	IsActive         *bool                      `json:"is_active"`
	IsPublished      *bool                      `json:"is_published"`
}

// ProductResponse represents a product response
type ProductResponse struct {
	ID               uuid.UUID              `json:"id"`
	SKU              string                 `json:"sku"`
	BrandID          *uuid.UUID             `json:"brand_id"`
	CategoryID       *uuid.UUID             `json:"category_id"`
	Name             map[string]string      `json:"name"`
	Description      map[string]string      `json:"description"`
	ShortDescription map[string]string      `json:"short_description"`
	Specifications   map[string]interface{} `json:"specifications"`
	Price            float64                `json:"price"`
	ComparePrice     *float64               `json:"compare_price,omitempty"`
	Cost             *float64               `json:"cost,omitempty"`
	Weight           *float64               `json:"weight,omitempty"`
	Images           []string               `json:"images"`
	MetaTitle        map[string]string      `json:"meta_title"`
	MetaDescription  map[string]string      `json:"meta_description"`
	MetaKeywords     []string               `json:"meta_keywords"`
	IsActive         bool                   `json:"is_active"`
	IsPublished      bool                   `json:"is_published"`
	TotalStock       int                    `json:"total_stock"`
	AvailableStock   int                    `json:"available_stock"`
	HasDiscount      bool                   `json:"has_discount"`
	DiscountPercent  int                    `json:"discount_percent,omitempty"`
	ViewCount        int                    `json:"view_count"`
	OrderCount       int                    `json:"order_count"`
	CreatedAt        string                 `json:"created_at"`
	UpdatedAt        string                 `json:"updated_at"`
}

// ProductListResponse represents a paginated list of products
type ProductListResponse struct {
	Items      []ProductResponse `json:"items"`
	Total      int               `json:"total"`
	Page       int               `json:"page"`
	PerPage    int               `json:"per_page"`
	TotalPages int               `json:"total_pages"`
}

// ============================================================================
// Use Cases
// ============================================================================

// CreateProduct creates a new product
func (s *Service) CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	// Validate SKU
	sku, err := product.NewSKU(req.SKU)
	if err != nil {
		return nil, pkgerrors.Validation("invalid SKU")
	}

	// Check if SKU already exists
	exists, err := s.repo.ExistsBySKU(sku)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, pkgerrors.Conflict("product with this SKU already exists")
	}

	// Create price
	price, err := product.NewPrice(decimal.NewFromFloat(req.Price), "USD")
	if err != nil {
		return nil, pkgerrors.Validation("invalid price")
	}

	// Create product
	p := product.NewProduct(
		sku,
		product.ProductName(req.Name),
		price,
	)

	// Set optional fields
	p.BrandID = req.BrandID
	p.CategoryID = req.CategoryID
	p.Description = product.ProductDescription(req.Description)
	p.ShortDescription = product.ProductDescription(req.ShortDescription)
	p.Specifications = product.Specifications(req.Specifications)
	p.Images = req.Images
	p.MetaTitle = product.ProductName(req.MetaTitle)
	p.MetaDescription = product.ProductDescription(req.MetaDescription)
	p.MetaKeywords = req.MetaKeywords

	if req.Cost != nil {
		cost, _ := product.NewPrice(decimal.NewFromFloat(*req.Cost), "USD")
		p.Cost = &cost
	}

	if req.Weight != nil {
		p.Weight = product.Weight{
			Value: decimal.NewFromFloat(*req.Weight),
			Unit:  "kg",
		}
	}

	// Save to database
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}

	s.log.WithField("product_id", p.ID).Info("Product created successfully")

	return s.toResponse(p), nil
}

// GetProduct gets a product by ID
func (s *Service) GetProduct(ctx context.Context, id uuid.UUID) (*ProductResponse, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Increment view count (async would be better in production)
	go func() {
		p.IncrementViewCount()
		_ = s.repo.Update(p)
	}()

	return s.toResponse(p), nil
}

// GetProductBySKU gets a product by SKU
func (s *Service) GetProductBySKU(ctx context.Context, sku string) (*ProductResponse, error) {
	productSKU, err := product.NewSKU(sku)
	if err != nil {
		return nil, pkgerrors.Validation("invalid SKU")
	}

	p, err := s.repo.FindBySKU(productSKU)
	if err != nil {
		return nil, err
	}

	return s.toResponse(p), nil
}

// UpdateProduct updates a product
func (s *Service) UpdateProduct(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*ProductResponse, error) {
	// Find existing product
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.BrandID != nil {
		p.BrandID = req.BrandID
	}
	if req.CategoryID != nil {
		p.CategoryID = req.CategoryID
	}
	if req.Name != nil {
		p.Name = product.ProductName(req.Name)
	}
	if req.Description != nil {
		p.Description = product.ProductDescription(req.Description)
	}
	if req.ShortDescription != nil {
		p.ShortDescription = product.ProductDescription(req.ShortDescription)
	}
	if req.Specifications != nil {
		p.Specifications = product.Specifications(req.Specifications)
	}
	if req.Price != nil {
		price, err := product.NewPrice(decimal.NewFromFloat(*req.Price), "USD")
		if err != nil {
			return nil, pkgerrors.Validation("invalid price")
		}
		if err := p.UpdatePrice(price); err != nil {
			return nil, err
		}
	}
	if req.Cost != nil {
		cost, _ := product.NewPrice(decimal.NewFromFloat(*req.Cost), "USD")
		p.Cost = &cost
	}
	if req.Weight != nil {
		p.Weight = product.Weight{
			Value: decimal.NewFromFloat(*req.Weight),
			Unit:  "kg",
		}
	}
	if req.Images != nil {
		p.Images = req.Images
	}
	if req.MetaTitle != nil {
		p.MetaTitle = product.ProductName(req.MetaTitle)
	}
	if req.MetaDescription != nil {
		p.MetaDescription = product.ProductDescription(req.MetaDescription)
	}
	if req.MetaKeywords != nil {
		p.MetaKeywords = req.MetaKeywords
	}
	if req.IsActive != nil {
		if *req.IsActive {
			p.Activate()
		} else {
			p.Deactivate()
		}
	}
	if req.IsPublished != nil {
		if *req.IsPublished {
			p.Publish()
		} else {
			p.Unpublish()
		}
	}

	// Save changes
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}

	s.log.WithField("product_id", p.ID).Info("Product updated successfully")

	return s.toResponse(p), nil
}

// DeleteProduct deletes a product
func (s *Service) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	// Check if product exists
	_, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Delete product
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	s.log.WithField("product_id", id).Info("Product deleted successfully")

	return nil
}

// ListProducts lists products with filters
func (s *Service) ListProducts(ctx context.Context, filter product.ProductFilter) (*ProductListResponse, error) {
	products, total, err := s.repo.List(filter)
	if err != nil {
		return nil, err
	}

	items := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		items = append(items, *s.toResponse(p))
	}

	perPage := filter.Limit
	if perPage <= 0 {
		perPage = 20
	}

	page := (filter.Offset / perPage) + 1
	totalPages := (total + perPage - 1) / perPage

	return &ProductListResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// ApplyDiscount applies a discount to a product
func (s *Service) ApplyDiscount(ctx context.Context, id uuid.UUID, percentage int) (*ProductResponse, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if err := p.ApplyDiscount(percentage); err != nil {
		return nil, pkgerrors.BadRequest(err.Error())
	}

	if err := s.repo.Update(p); err != nil {
		return nil, err
	}

	s.log.WithField("product_id", id).Infof("Applied %d%% discount", percentage)

	return s.toResponse(p), nil
}

// RemoveDiscount removes discount from a product
func (s *Service) RemoveDiscount(ctx context.Context, id uuid.UUID) (*ProductResponse, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	p.RemoveDiscount()

	if err := s.repo.Update(p); err != nil {
		return nil, err
	}

	s.log.WithField("product_id", id).Info("Removed discount")

	return s.toResponse(p), nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// toResponse converts domain Product to ProductResponse
func (s *Service) toResponse(p *product.Product) *ProductResponse {
	resp := &ProductResponse{
		ID:               p.ID,
		SKU:              p.SKU.String(),
		BrandID:          p.BrandID,
		CategoryID:       p.CategoryID,
		Name:             p.Name,
		Description:      p.Description,
		ShortDescription: p.ShortDescription,
		Specifications:   p.Specifications,
		Price:            p.Price.Amount.InexactFloat64(),
		Images:           p.Images,
		MetaTitle:        p.MetaTitle,
		MetaDescription:  p.MetaDescription,
		MetaKeywords:     p.MetaKeywords,
		IsActive:         p.IsActive,
		IsPublished:      p.IsPublished,
		TotalStock:       p.TotalStock,
		AvailableStock:   p.AvailableStock(),
		HasDiscount:      p.HasDiscount(),
		ViewCount:        p.ViewCount,
		OrderCount:       p.OrderCount,
		CreatedAt:        p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:        p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if p.ComparePrice != nil {
		comparePrice := p.ComparePrice.Amount.InexactFloat64()
		resp.ComparePrice = &comparePrice
	}

	if p.Cost != nil {
		cost := p.Cost.Amount.InexactFloat64()
		resp.Cost = &cost
	}

	if p.Weight.Value.IsPositive() {
		weight := p.Weight.Value.InexactFloat64()
		resp.Weight = &weight
	}

	if p.HasDiscount() {
		resp.DiscountPercent = p.DiscountPercentage()
	}

	return resp
}