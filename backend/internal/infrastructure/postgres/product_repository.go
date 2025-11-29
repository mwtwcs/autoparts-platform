package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/yourorg/autoparts-platform/backend/internal/domain/product"
	pkgerrors "github.com/yourorg/autoparts-platform/backend/pkg/errors"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

// ProductRepository implements product.Repository
type ProductRepository struct {
	db  *DB
	log *logger.Logger
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *DB, log *logger.Logger) *ProductRepository {
	return &ProductRepository{
		db:  db,
		log: log,
	}
}

// productModel represents product table schema
type productModel struct {
	ID               uuid.UUID       `db:"id"`
	SKU              string          `db:"sku"`
	BrandID          *uuid.UUID      `db:"brand_id"`
	CategoryID       *uuid.UUID      `db:"category_id"`
	Name             json.RawMessage `db:"name"`
	Description      json.RawMessage `db:"description"`
	ShortDescription json.RawMessage `db:"short_description"`
	Specifications   json.RawMessage `db:"specifications"`
	Price            decimal.Decimal `db:"price"`
	ComparePrice     *decimal.Decimal `db:"compare_price"`
	Cost             *decimal.Decimal `db:"cost"`
	Weight           *decimal.Decimal `db:"weight"`
	Dimensions       json.RawMessage `db:"dimensions"`
	Images           pq.StringArray  `db:"images"`
	Videos           pq.StringArray  `db:"videos"`
	MetaTitle        json.RawMessage `db:"meta_title"`
	MetaDescription  json.RawMessage `db:"meta_description"`
	MetaKeywords     pq.StringArray  `db:"meta_keywords"`
	IsActive         bool            `db:"is_active"`
	IsPublished      bool            `db:"is_published"`
	PublishedAt      *sql.NullTime   `db:"published_at"`
	TotalStock       int             `db:"total_stock"`
	ReservedStock    int             `db:"reserved_stock"`
	ViewCount        int             `db:"view_count"`
	OrderCount       int             `db:"order_count"`
	CreatedAt        sql.NullTime    `db:"created_at"`
	UpdatedAt        sql.NullTime    `db:"updated_at"`
}

// ============================================================================
// Mapping Functions
// ============================================================================

// toModel converts domain Product to database model
func (r *ProductRepository) toModel(p *product.Product) (*productModel, error) {
	nameJSON, err := json.Marshal(p.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal name: %w", err)
	}

	descJSON, err := json.Marshal(p.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal description: %w", err)
	}

	shortDescJSON, err := json.Marshal(p.ShortDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal short_description: %w", err)
	}

	specsJSON, err := json.Marshal(p.Specifications)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal specifications: %w", err)
	}

	dimsJSON, err := json.Marshal(p.Dimensions)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal dimensions: %w", err)
	}

	metaTitleJSON, err := json.Marshal(p.MetaTitle)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal meta_title: %w", err)
	}

	metaDescJSON, err := json.Marshal(p.MetaDescription)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal meta_description: %w", err)
	}

	var publishedAt *sql.NullTime
	if p.PublishedAt != nil {
		publishedAt = &sql.NullTime{Time: *p.PublishedAt, Valid: true}
	}

	var weight *decimal.Decimal
	if p.Weight.Value.IsPositive() {
		weight = &p.Weight.Value
	}

	return &productModel{
		ID:               p.ID,
		SKU:              p.SKU.String(),
		BrandID:          p.BrandID,
		CategoryID:       p.CategoryID,
		Name:             nameJSON,
		Description:      descJSON,
		ShortDescription: shortDescJSON,
		Specifications:   specsJSON,
		Price:            p.Price.Amount,
		ComparePrice:     p.ComparePrice,
		Cost:             p.Cost,
		Weight:           weight,
		Dimensions:       dimsJSON,
		Images:           p.Images,
		Videos:           p.Videos,
		MetaTitle:        metaTitleJSON,
		MetaDescription:  metaDescJSON,
		MetaKeywords:     p.MetaKeywords,
		IsActive:         p.IsActive,
		IsPublished:      p.IsPublished,
		PublishedAt:      publishedAt,
		TotalStock:       p.TotalStock,
		ReservedStock:    p.ReservedStock,
		ViewCount:        p.ViewCount,
		OrderCount:       p.OrderCount,
		CreatedAt:        sql.NullTime{Time: p.CreatedAt, Valid: true},
		UpdatedAt:        sql.NullTime{Time: p.UpdatedAt, Valid: true},
	}, nil
}

// toDomain converts database model to domain Product
func (r *ProductRepository) toDomain(m *productModel) (*product.Product, error) {
	var name product.ProductName
	if err := json.Unmarshal(m.Name, &name); err != nil {
		return nil, fmt.Errorf("failed to unmarshal name: %w", err)
	}

	var description product.ProductDescription
	if err := json.Unmarshal(m.Description, &description); err != nil {
		return nil, fmt.Errorf("failed to unmarshal description: %w", err)
	}

	var shortDesc product.ProductDescription
	if err := json.Unmarshal(m.ShortDescription, &shortDesc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal short_description: %w", err)
	}

	var specs product.Specifications
	if err := json.Unmarshal(m.Specifications, &specs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal specifications: %w", err)
	}

	var dims product.Dimensions
	if err := json.Unmarshal(m.Dimensions, &dims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal dimensions: %w", err)
	}

	var metaTitle product.ProductName
	if err := json.Unmarshal(m.MetaTitle, &metaTitle); err != nil {
		return nil, fmt.Errorf("failed to unmarshal meta_title: %w", err)
	}

	var metaDesc product.ProductDescription
	if err := json.Unmarshal(m.MetaDescription, &metaDesc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal meta_description: %w", err)
	}

	sku, err := product.NewSKU(m.SKU)
	if err != nil {
		return nil, fmt.Errorf("failed to create SKU: %w", err)
	}

	price, err := product.NewPrice(m.Price, "USD")
	if err != nil {
		return nil, fmt.Errorf("failed to create price: %w", err)
	}

	var weight product.Weight
	if m.Weight != nil {
		weight = product.Weight{
			Value: *m.Weight,
			Unit:  "kg",
		}
	}

	p := &product.Product{
		ID:               m.ID,
		SKU:              sku,
		BrandID:          m.BrandID,
		CategoryID:       m.CategoryID,
		Name:             name,
		Description:      description,
		ShortDescription: shortDesc,
		Specifications:   specs,
		Price:            price,
		Weight:           weight,
		Dimensions:       dims,
		Images:           m.Images,
		Videos:           m.Videos,
		MetaTitle:        metaTitle,
		MetaDescription:  metaDesc,
		MetaKeywords:     m.MetaKeywords,
		IsActive:         m.IsActive,
		IsPublished:      m.IsPublished,
		TotalStock:       m.TotalStock,
		ReservedStock:    m.ReservedStock,
		ViewCount:        m.ViewCount,
		OrderCount:       m.OrderCount,
		CreatedAt:        m.CreatedAt.Time,
		UpdatedAt:        m.UpdatedAt.Time,
	}

	if m.ComparePrice != nil {
		comparePrice, _ := product.NewPrice(*m.ComparePrice, "USD")
		p.ComparePrice = &comparePrice
	}

	if m.Cost != nil {
		cost, _ := product.NewPrice(*m.Cost, "USD")
		p.Cost = &cost
	}

	if m.PublishedAt != nil && m.PublishedAt.Valid {
		p.PublishedAt = &m.PublishedAt.Time
	}

	return p, nil
}

// ============================================================================
// Repository Implementation
// ============================================================================

// Create creates a new product
func (r *ProductRepository) Create(p *product.Product) error {
	ctx := context.Background()

	model, err := r.toModel(p)
	if err != nil {
		return fmt.Errorf("failed to convert to model: %w", err)
	}

	query := `
		INSERT INTO products (
			id, sku, brand_id, category_id, name, description, short_description,
			specifications, price, compare_price, cost, weight, dimensions,
			images, videos, meta_title, meta_description, meta_keywords,
			is_active, is_published, published_at,
			total_stock, reserved_stock, view_count, order_count,
			created_at, updated_at
		) VALUES (
			:id, :sku, :brand_id, :category_id, :name, :description, :short_description,
			:specifications, :price, :compare_price, :cost, :weight, :dimensions,
			:images, :videos, :meta_title, :meta_description, :meta_keywords,
			:is_active, :is_published, :published_at,
			:total_stock, :reserved_stock, :view_count, :order_count,
			:created_at, :updated_at
		)
	`

	_, err = r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		r.log.WithError(err).Error("Failed to create product")
		return pkgerrors.Database("create product", err)
	}

	r.log.WithField("product_id", p.ID).Info("Product created")
	return nil
}

// FindByID finds a product by ID
func (r *ProductRepository) FindByID(id uuid.UUID) (*product.Product, error) {
	ctx := context.Background()

	var model productModel
	query := `SELECT * FROM products WHERE id = $1`

	err := r.db.GetContext(ctx, &model, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgerrors.NotFoundWithID("Product", id.String())
		}
		r.log.WithError(err).Error("Failed to find product by ID")
		return nil, pkgerrors.Database("find product", err)
	}

	return r.toDomain(&model)
}

// FindBySKU finds a product by SKU
func (r *ProductRepository) FindBySKU(sku product.SKU) (*product.Product, error) {
	ctx := context.Background()

	var model productModel
	query := `SELECT * FROM products WHERE sku = $1`

	err := r.db.GetContext(ctx, &model, query, sku.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgerrors.NotFound("Product")
		}
		r.log.WithError(err).Error("Failed to find product by SKU")
		return nil, pkgerrors.Database("find product", err)
	}

	return r.toDomain(&model)
}

// Update updates a product
func (r *ProductRepository) Update(p *product.Product) error {
	ctx := context.Background()

	model, err := r.toModel(p)
	if err != nil {
		return fmt.Errorf("failed to convert to model: %w", err)
	}

	query := `
		UPDATE products SET
			sku = :sku,
			brand_id = :brand_id,
			category_id = :category_id,
			name = :name,
			description = :description,
			short_description = :short_description,
			specifications = :specifications,
			price = :price,
			compare_price = :compare_price,
			cost = :cost,
			weight = :weight,
			dimensions = :dimensions,
			images = :images,
			videos = :videos,
			meta_title = :meta_title,
			meta_description = :meta_description,
			meta_keywords = :meta_keywords,
			is_active = :is_active,
			is_published = :is_published,
			published_at = :published_at,
			total_stock = :total_stock,
			reserved_stock = :reserved_stock,
			view_count = :view_count,
			order_count = :order_count,
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		r.log.WithError(err).Error("Failed to update product")
		return pkgerrors.Database("update product", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return pkgerrors.NotFoundWithID("Product", p.ID.String())
	}

	r.log.WithField("product_id", p.ID).Info("Product updated")
	return nil
}

// Delete deletes a product
func (r *ProductRepository) Delete(id uuid.UUID) error {
	ctx := context.Background()

	query := `DELETE FROM products WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.log.WithError(err).Error("Failed to delete product")
		return pkgerrors.Database("delete product", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return pkgerrors.NotFoundWithID("Product", id.String())
	}

	r.log.WithField("product_id", id).Info("Product deleted")
	return nil
}

// List lists products with filters
func (r *ProductRepository) List(filter product.ProductFilter) ([]*product.Product, int, error) {
	ctx := context.Background()

	// Build WHERE clause
	var whereClauses []string
	var args []interface{}
	argIndex := 1

	if filter.BrandID != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("brand_id = $%d", argIndex))
		args = append(args, *filter.BrandID)
		argIndex++
	}

	if filter.CategoryID != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("category_id = $%d", argIndex))
		args = append(args, *filter.CategoryID)
		argIndex++
	}

	if filter.IsActive != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	if filter.IsPublished != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("is_published = $%d", argIndex))
		args = append(args, *filter.IsPublished)
		argIndex++
	}

	if filter.Search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(name::text ILIKE $%d OR sku ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+filter.Search+"%")
		argIndex++
	}

	if filter.MinPrice != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("price >= $%d", argIndex))
		args = append(args, filter.MinPrice)
		argIndex++
	}

	if filter.MaxPrice != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("price <= $%d", argIndex))
		args = append(args, filter.MaxPrice)
		argIndex++
	}

	if filter.InStock != nil && *filter.InStock {
		whereClauses = append(whereClauses, "(total_stock - reserved_stock) > 0")
	}

	// Build query
	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + whereClauses[0]
		for i := 1; i < len(whereClauses); i++ {
			whereClause += " AND " + whereClauses[i]
		}
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products %s", whereClause)
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		r.log.WithError(err).Error("Failed to count products")
		return nil, 0, pkgerrors.Database("count products", err)
	}

	// Build ORDER BY
	allowedSortFields := map[string]string{
		"price":      "price",
		"created_at": "created_at",
		"name":       "name",
		"popularity": "order_count",
		"default":    "created_at",
	}
	orderBy := BuildOrderBy(filter.SortBy, filter.SortOrder, allowedSortFields)

	// Build pagination
	pagination := BuildPagination(filter.Limit, filter.Offset)

	// Query products
	query := fmt.Sprintf(
		"SELECT * FROM products %s %s %s",
		whereClause,
		orderBy,
		pagination,
	)

	var models []productModel
	if err := r.db.SelectContext(ctx, &models, query, args...); err != nil {
		r.log.WithError(err).Error("Failed to list products")
		return nil, 0, pkgerrors.Database("list products", err)
	}

	// Convert to domain
	products := make([]*product.Product, 0, len(models))
	for _, model := range models {
		p, err := r.toDomain(&model)
		if err != nil {
			r.log.WithError(err).Error("Failed to convert product to domain")
			continue
		}
		products = append(products, p)
	}

	return products, total, nil
}

// ExistsBySKU checks if SKU exists
func (r *ProductRepository) ExistsBySKU(sku product.SKU) (bool, error) {
	ctx := context.Background()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE sku = $1)`

	err := r.db.GetContext(ctx, &exists, query, sku.String())
	if err != nil {
		r.log.WithError(err).Error("Failed to check if SKU exists")
		return false, pkgerrors.Database("check SKU exists", err)
	}

	return exists, nil
}