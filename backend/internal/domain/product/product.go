package product

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Product errors
var (
	ErrInvalidSKU              = errors.New("invalid SKU")
	ErrInvalidPrice            = errors.New("invalid price")
	ErrProductNotAvailable     = errors.New("product not available")
	ErrInsufficientStock       = errors.New("insufficient stock")
	ErrInvalidDiscountPercent  = errors.New("invalid discount percentage")
)

// Product represents a product in the catalog
type Product struct {
	// Identity
	ID  uuid.UUID
	SKU SKU

	// Basic Info
	BrandID    *uuid.UUID
	CategoryID *uuid.UUID

	// Content (i18n)
	Name             ProductName
	Description      ProductDescription
	ShortDescription ProductDescription
	Specifications   Specifications

	// Pricing
	Price        Price
	ComparePrice *Price // Original price (for showing discounts)
	Cost         *Price // Cost price (internal use)

	// Physical
	Weight     Weight
	Dimensions Dimensions

	// Media
	Images []string
	Videos []string

	// SEO
	MetaTitle       ProductName
	MetaDescription ProductDescription
	MetaKeywords    []string

	// Status
	IsActive    bool
	IsPublished bool
	PublishedAt *time.Time

	// Stock (denormalized for quick access)
	TotalStock    int
	ReservedStock int

	// Metrics (denormalized)
	ViewCount  int
	OrderCount int

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SKU represents a Stock Keeping Unit
type SKU struct {
	Value string
}

// NewSKU creates a new SKU
func NewSKU(value string) (SKU, error) {
	if value == "" {
		return SKU{}, ErrInvalidSKU
	}
	// Add more validation if needed (format, length, etc.)
	return SKU{Value: value}, nil
}

// String returns string representation
func (s SKU) String() string {
	return s.Value
}

// Price represents a monetary value
type Price struct {
	Amount   decimal.Decimal
	Currency string // ISO 4217 (USD, EUR, etc.)
}

// NewPrice creates a new Price
func NewPrice(amount decimal.Decimal, currency string) (Price, error) {
	if amount.IsNegative() {
		return Price{}, ErrInvalidPrice
	}
	if currency == "" {
		currency = "USD" // Default currency
	}
	return Price{
		Amount:   amount,
		Currency: currency,
	}, nil
}

// IsZero returns true if price is zero
func (p Price) IsZero() bool {
	return p.Amount.IsZero()
}

// GreaterThan returns true if this price is greater than another
func (p Price) GreaterThan(other Price) bool {
	return p.Amount.GreaterThan(other.Amount)
}

// String returns formatted price
func (p Price) String() string {
	return p.Currency + " " + p.Amount.StringFixed(2)
}

// ProductName represents multi-language product name
type ProductName map[string]string // {"en": "Oil Filter", "ru": "Масляный фильтр"}

// Get returns name in specified language
func (n ProductName) Get(lang string) string {
	if name, ok := n[lang]; ok {
		return name
	}
	// Fallback to English
	if name, ok := n["en"]; ok {
		return name
	}
	// Return any available
	for _, name := range n {
		return name
	}
	return ""
}

// ProductDescription represents multi-language description
type ProductDescription map[string]string

// Get returns description in specified language
func (d ProductDescription) Get(lang string) string {
	if desc, ok := d[lang]; ok {
		return desc
	}
	if desc, ok := d["en"]; ok {
		return desc
	}
	for _, desc := range d {
		return desc
	}
	return ""
}

// Specifications represents technical specifications
type Specifications map[string]interface{}

// Weight represents product weight
type Weight struct {
	Value decimal.Decimal
	Unit  string // "kg", "lb", "g"
}

// Dimensions represents product dimensions
type Dimensions struct {
	Length decimal.Decimal
	Width  decimal.Decimal
	Height decimal.Decimal
	Unit   string // "cm", "in", "mm"
}

// Volume calculates volume
func (d Dimensions) Volume() decimal.Decimal {
	return d.Length.Mul(d.Width).Mul(d.Height)
}

// ============================================================================
// Business Logic Methods
// ============================================================================

// NewProduct creates a new Product
func NewProduct(
	sku SKU,
	name ProductName,
	price Price,
) *Product {
	now := time.Now()
	return &Product{
		ID:          uuid.New(),
		SKU:         sku,
		Name:        name,
		Price:       price,
		IsActive:    false, // Needs to be activated
		IsPublished: false, // Needs to be published
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// CanBePurchased checks if product can be purchased
func (p *Product) CanBePurchased() bool {
	return p.IsActive &&
		p.IsPublished &&
		p.AvailableStock() > 0
}

// AvailableStock returns available stock quantity
func (p *Product) AvailableStock() int {
	return p.TotalStock - p.ReservedStock
}

// Activate activates the product
func (p *Product) Activate() {
	p.IsActive = true
	p.UpdatedAt = time.Now()
}

// Deactivate deactivates the product
func (p *Product) Deactivate() {
	p.IsActive = false
	p.UpdatedAt = time.Now()
}

// Publish publishes the product
func (p *Product) Publish() {
	if !p.IsPublished {
		now := time.Now()
		p.IsPublished = true
		p.PublishedAt = &now
		p.UpdatedAt = now
	}
}

// Unpublish unpublishes the product
func (p *Product) Unpublish() {
	p.IsPublished = false
	p.PublishedAt = nil
	p.UpdatedAt = time.Now()
}

// UpdatePrice updates product price
func (p *Product) UpdatePrice(newPrice Price) error {
	if newPrice.Amount.IsNegative() {
		return ErrInvalidPrice
	}
	p.Price = newPrice
	p.UpdatedAt = time.Now()
	return nil
}

// ApplyDiscount applies a discount percentage
func (p *Product) ApplyDiscount(percentage int) error {
	if percentage < 0 || percentage > 100 {
		return ErrInvalidDiscountPercent
	}

	// Save original price
	p.ComparePrice = &p.Price

	// Calculate new price
	discountAmount := p.Price.Amount.
		Mul(decimal.NewFromInt(int64(percentage))).
		Div(decimal.NewFromInt(100))

	newAmount := p.Price.Amount.Sub(discountAmount)
	p.Price.Amount = newAmount
	p.UpdatedAt = time.Now()

	return nil
}

// RemoveDiscount removes discount and restores original price
func (p *Product) RemoveDiscount() {
	if p.ComparePrice != nil {
		p.Price = *p.ComparePrice
		p.ComparePrice = nil
		p.UpdatedAt = time.Now()
	}
}

// HasDiscount returns true if product has a discount
func (p *Product) HasDiscount() bool {
	return p.ComparePrice != nil && p.ComparePrice.Amount.GreaterThan(p.Price.Amount)
}

// DiscountPercentage calculates discount percentage
func (p *Product) DiscountPercentage() int {
	if !p.HasDiscount() {
		return 0
	}

	discount := p.ComparePrice.Amount.Sub(p.Price.Amount)
	percentage := discount.Div(p.ComparePrice.Amount).Mul(decimal.NewFromInt(100))

	return int(percentage.IntPart())
}

// IncrementViewCount increments view counter
func (p *Product) IncrementViewCount() {
	p.ViewCount++
}

// IncrementOrderCount increments order counter
func (p *Product) IncrementOrderCount() {
	p.OrderCount++
}

// UpdateStock updates total stock
func (p *Product) UpdateStock(quantity int) {
	p.TotalStock = quantity
	p.UpdatedAt = time.Now()
}

// ReserveStock reserves stock for an order
func (p *Product) ReserveStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	if p.AvailableStock() < quantity {
		return ErrInsufficientStock
	}

	p.ReservedStock += quantity
	p.UpdatedAt = time.Now()
	return nil
}

// ReleaseStock releases reserved stock
func (p *Product) ReleaseStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	if p.ReservedStock < quantity {
		return errors.New("not enough reserved stock")
	}

	p.ReservedStock -= quantity
	p.UpdatedAt = time.Now()
	return nil
}

// FulfillStock fulfills an order (removes from total and reserved)
func (p *Product) FulfillStock(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	if p.ReservedStock < quantity {
		return errors.New("not enough reserved stock")
	}

	if p.TotalStock < quantity {
		return errors.New("not enough total stock")
	}

	p.TotalStock -= quantity
	p.ReservedStock -= quantity
	p.UpdatedAt = time.Now()
	return nil
}

// ============================================================================
// Repository Interface
// ============================================================================

// Repository defines methods for product persistence
type Repository interface {
	// Create creates a new product
	Create(product *Product) error

	// FindByID finds a product by ID
	FindByID(id uuid.UUID) (*Product, error)

	// FindBySKU finds a product by SKU
	FindBySKU(sku SKU) (*Product, error)

	// Update updates a product
	Update(product *Product) error

	// Delete deletes a product
	Delete(id uuid.UUID) error

	// List lists products with filters
	List(filter ProductFilter) ([]*Product, int, error)

	// ExistsBySKU checks if SKU exists
	ExistsBySKU(sku SKU) (bool, error)
}

// ProductFilter represents filter criteria for listing products
type ProductFilter struct {
	BrandID    *uuid.UUID
	CategoryID *uuid.UUID
	IsActive   *bool
	IsPublished *bool
	Search     string
	MinPrice   *decimal.Decimal
	MaxPrice   *decimal.Decimal
	InStock    *bool

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "price", "created_at", "name", "popularity"
	SortOrder string // "asc", "desc"
}