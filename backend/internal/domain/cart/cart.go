package cart

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Cart errors
var (
	ErrCartNotFound        = errors.New("cart not found")
	ErrItemNotFound        = errors.New("item not found in cart")
	ErrInvalidQuantity     = errors.New("invalid quantity")
	ErrProductNotAvailable = errors.New("product not available")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrCartExpired         = errors.New("cart expired")
)

// Cart represents a shopping cart
type Cart struct {
	// Identity
	ID        uuid.UUID
	UserID    *uuid.UUID // Null for guest carts
	SessionID string     // For guest identification

	// Items
	Items []CartItem

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
	ExpiresAt time.Time // Guest carts expire after 30 days
}

// CartItem represents an item in the cart
type CartItem struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	SKU       string
	Name      string
	Price     decimal.Decimal // Price at the time of adding
	Quantity  int

	// Product details (cached for performance)
	ImageURL     string
	IsAvailable  bool
	StockLevel   int

	AddedAt   time.Time
	UpdatedAt time.Time
}

// ============================================================================
// Business Logic Methods - Cart
// ============================================================================

// NewCart creates a new Cart
func NewCart(userID *uuid.UUID, sessionID string) *Cart {
	now := time.Now()
	expiresAt := now.Add(30 * 24 * time.Hour) // 30 days for guest carts

	return &Cart{
		ID:        uuid.New(),
		UserID:    userID,
		SessionID: sessionID,
		Items:     []CartItem{},
		CreatedAt: now,
		UpdatedAt: now,
		ExpiresAt: expiresAt,
	}
}

// IsExpired checks if cart is expired
func (c *Cart) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}

// IsEmpty checks if cart is empty
func (c *Cart) IsEmpty() bool {
	return len(c.Items) == 0
}

// ItemCount returns total number of items in cart
func (c *Cart) ItemCount() int {
	count := 0
	for _, item := range c.Items {
		count += item.Quantity
	}
	return count
}

// FindItem finds an item by product ID
func (c *Cart) FindItem(productID uuid.UUID) *CartItem {
	for i := range c.Items {
		if c.Items[i].ProductID == productID {
			return &c.Items[i]
		}
	}
	return nil
}

// AddItem adds an item to the cart
func (c *Cart) AddItem(
	productID uuid.UUID,
	sku, name string,
	price decimal.Decimal,
	quantity int,
	imageURL string,
	stockLevel int,
) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if stockLevel < quantity {
		return ErrInsufficientStock
	}

	// Check if item already exists
	existingItem := c.FindItem(productID)
	if existingItem != nil {
		// Update quantity
		newQuantity := existingItem.Quantity + quantity
		if stockLevel < newQuantity {
			return ErrInsufficientStock
		}

		existingItem.Quantity = newQuantity
		existingItem.UpdatedAt = time.Now()
		c.UpdatedAt = time.Now()
		return nil
	}

	// Add new item
	item := CartItem{
		ID:          uuid.New(),
		ProductID:   productID,
		SKU:         sku,
		Name:        name,
		Price:       price,
		Quantity:    quantity,
		ImageURL:    imageURL,
		IsAvailable: true,
		StockLevel:  stockLevel,
		AddedAt:     time.Now(),
		UpdatedAt:   time.Now(),
	}

	c.Items = append(c.Items, item)
	c.UpdatedAt = time.Now()

	return nil
}

// UpdateItemQuantity updates quantity of an item
func (c *Cart) UpdateItemQuantity(productID uuid.UUID, quantity int) error {
	if quantity < 0 {
		return ErrInvalidQuantity
	}

	// If quantity is 0, remove item
	if quantity == 0 {
		return c.RemoveItem(productID)
	}

	item := c.FindItem(productID)
	if item == nil {
		return ErrItemNotFound
	}

	if item.StockLevel < quantity {
		return ErrInsufficientStock
	}

	item.Quantity = quantity
	item.UpdatedAt = time.Now()
	c.UpdatedAt = time.Now()

	return nil
}

// RemoveItem removes an item from the cart
func (c *Cart) RemoveItem(productID uuid.UUID) error {
	for i, item := range c.Items {
		if item.ProductID == productID {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			c.UpdatedAt = time.Now()
			return nil
		}
	}
	return ErrItemNotFound
}

// Clear clears all items from the cart
func (c *Cart) Clear() {
	c.Items = []CartItem{}
	c.UpdatedAt = time.Now()
}

// CalculateSubtotal calculates cart subtotal
func (c *Cart) CalculateSubtotal() decimal.Decimal {
	total := decimal.Zero
	for _, item := range c.Items {
		itemTotal := item.Price.Mul(decimal.NewFromInt(int64(item.Quantity)))
		total = total.Add(itemTotal)
	}
	return total
}

// CalculateTotal calculates cart total (with potential discounts)
func (c *Cart) CalculateTotal() decimal.Decimal {
	// For now, just return subtotal
	// In real implementation, apply discounts, coupons, etc.
	return c.CalculateSubtotal()
}

// UpdateItemAvailability updates availability of an item
func (c *Cart) UpdateItemAvailability(productID uuid.UUID, isAvailable bool, stockLevel int) {
	item := c.FindItem(productID)
	if item != nil {
		item.IsAvailable = isAvailable
		item.StockLevel = stockLevel
		item.UpdatedAt = time.Now()
		c.UpdatedAt = time.Now()
	}
}

// UpdateItemPrice updates price of an item (when price changes)
func (c *Cart) UpdateItemPrice(productID uuid.UUID, newPrice decimal.Decimal) {
	item := c.FindItem(productID)
	if item != nil {
		item.Price = newPrice
		item.UpdatedAt = time.Now()
		c.UpdatedAt = time.Now()
	}
}

// HasUnavailableItems checks if cart has any unavailable items
func (c *Cart) HasUnavailableItems() bool {
	for _, item := range c.Items {
		if !item.IsAvailable || item.StockLevel < item.Quantity {
			return true
		}
	}
	return false
}

// GetUnavailableItems returns list of unavailable items
func (c *Cart) GetUnavailableItems() []CartItem {
	unavailable := []CartItem{}
	for _, item := range c.Items {
		if !item.IsAvailable || item.StockLevel < item.Quantity {
			unavailable = append(unavailable, item)
		}
	}
	return unavailable
}

// MergeWith merges another cart into this one
func (c *Cart) MergeWith(other *Cart) error {
	for _, otherItem := range other.Items {
		existingItem := c.FindItem(otherItem.ProductID)
		if existingItem != nil {
			// Update quantity
			newQuantity := existingItem.Quantity + otherItem.Quantity
			if otherItem.StockLevel < newQuantity {
				// If not enough stock, just use the stock level
				newQuantity = otherItem.StockLevel
			}
			existingItem.Quantity = newQuantity
			existingItem.UpdatedAt = time.Now()
		} else {
			// Add new item
			c.Items = append(c.Items, otherItem)
		}
	}

	c.UpdatedAt = time.Now()
	return nil
}

// ConvertToUserCart converts a guest cart to a user cart
func (c *Cart) ConvertToUserCart(userID uuid.UUID) {
	c.UserID = &userID
	c.UpdatedAt = time.Now()
	// Extend expiration for user carts
	c.ExpiresAt = time.Now().Add(365 * 24 * time.Hour) // 1 year
}

// ExtendExpiration extends cart expiration
func (c *Cart) ExtendExpiration(duration time.Duration) {
	c.ExpiresAt = time.Now().Add(duration)
	c.UpdatedAt = time.Now()
}

// ============================================================================
// Business Logic Methods - CartItem
// ============================================================================

// Subtotal calculates item subtotal
func (i *CartItem) Subtotal() decimal.Decimal {
	return i.Price.Mul(decimal.NewFromInt(int64(i.Quantity)))
}

// IsInStock checks if item is in stock
func (i *CartItem) IsInStock() bool {
	return i.IsAvailable && i.StockLevel >= i.Quantity
}

// ============================================================================
// Repository Interface
// ============================================================================

// Repository defines methods for cart persistence
type Repository interface {
	// Create creates a new cart
	Create(cart *Cart) error

	// FindByID finds a cart by ID
	FindByID(id uuid.UUID) (*Cart, error)

	// FindByUserID finds a cart by user ID
	FindByUserID(userID uuid.UUID) (*Cart, error)

	// FindBySessionID finds a cart by session ID
	FindBySessionID(sessionID string) (*Cart, error)

	// Update updates a cart
	Update(cart *Cart) error

	// Delete deletes a cart
	Delete(id uuid.UUID) error

	// DeleteExpired deletes expired carts
	DeleteExpired() error

	// GetOrCreate gets existing cart or creates a new one
	GetOrCreate(userID *uuid.UUID, sessionID string) (*Cart, error)
}

// ============================================================================
// Domain Events
// ============================================================================

// CartItemAdded event
type CartItemAdded struct {
	CartID    uuid.UUID
	ProductID uuid.UUID
	Quantity  int
	Timestamp time.Time
}

// CartItemRemoved event
type CartItemRemoved struct {
	CartID    uuid.UUID
	ProductID uuid.UUID
	Timestamp time.Time
}

// CartItemQuantityUpdated event
type CartItemQuantityUpdated struct {
	CartID      uuid.UUID
	ProductID   uuid.UUID
	OldQuantity int
	NewQuantity int
	Timestamp   time.Time
}

// CartCleared event
type CartCleared struct {
	CartID    uuid.UUID
	Timestamp time.Time
}

// CartAbandoned event (when cart is not converted to order)
type CartAbandoned struct {
	CartID    uuid.UUID
	UserID    *uuid.UUID
	Total     decimal.Decimal
	Timestamp time.Time
}