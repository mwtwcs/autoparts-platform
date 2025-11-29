package inventory

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Inventory errors
var (
	ErrInvalidQuantity        = errors.New("invalid quantity")
	ErrInsufficientStock      = errors.New("insufficient stock")
	ErrNotEnoughReserved      = errors.New("not enough reserved stock")
	ErrInvalidReleaseQuantity = errors.New("invalid release quantity")
	ErrWarehouseNotActive     = errors.New("warehouse is not active")
	ErrStockLevelExceeded     = errors.New("stock level exceeded maximum")
)

// ============================================================================
// Warehouse Aggregate
// ============================================================================

// Warehouse represents a physical warehouse
type Warehouse struct {
	// Identity
	ID   uuid.UUID
	Name string
	Code string // Unique warehouse code

	// Location
	Address Address

	// Contact
	Phone string
	Email string

	// Settings
	IsActive bool
	Priority int // For stock allocation (higher = preferred)

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Address represents warehouse address
type Address struct {
	AddressLine1 string
	AddressLine2 *string
	City         string
	State        string
	PostalCode   string
	Country      string // ISO 3166-1 alpha-2
}

// NewWarehouse creates a new Warehouse
func NewWarehouse(name, code string, address Address) *Warehouse {
	now := time.Now()
	return &Warehouse{
		ID:        uuid.New(),
		Name:      name,
		Code:      code,
		Address:   address,
		IsActive:  true,
		Priority:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Activate activates the warehouse
func (w *Warehouse) Activate() {
	w.IsActive = true
	w.UpdatedAt = time.Now()
}

// Deactivate deactivates the warehouse
func (w *Warehouse) Deactivate() {
	w.IsActive = false
	w.UpdatedAt = time.Now()
}

// SetPriority sets warehouse priority
func (w *Warehouse) SetPriority(priority int) {
	w.Priority = priority
	w.UpdatedAt = time.Now()
}

// ============================================================================
// InventoryItem Aggregate
// ============================================================================

// InventoryItem represents product stock in a warehouse
type InventoryItem struct {
	// Identity
	ID          uuid.UUID
	ProductID   uuid.UUID
	WarehouseID uuid.UUID

	// Stock
	Quantity         int // Total quantity
	ReservedQuantity int // Reserved for orders

	// Stock Levels (for reordering)
	MinStockLevel int // Alert threshold
	MaxStockLevel int // Maximum capacity

	// Location in warehouse
	Bin   *string
	Aisle *string
	Shelf *string

	// Timestamps
	UpdatedAt time.Time
}

// NewInventoryItem creates a new InventoryItem
func NewInventoryItem(productID, warehouseID uuid.UUID, quantity int) *InventoryItem {
	return &InventoryItem{
		ID:               uuid.New(),
		ProductID:        productID,
		WarehouseID:      warehouseID,
		Quantity:         quantity,
		ReservedQuantity: 0,
		MinStockLevel:    10,  // Default
		MaxStockLevel:    1000, // Default
		UpdatedAt:        time.Now(),
	}
}

// AvailableQuantity returns available (unreserved) quantity
func (i *InventoryItem) AvailableQuantity() int {
	return i.Quantity - i.ReservedQuantity
}

// Reserve reserves stock for an order
func (i *InventoryItem) Reserve(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if i.AvailableQuantity() < quantity {
		return ErrInsufficientStock
	}

	i.ReservedQuantity += quantity
	i.UpdatedAt = time.Now()

	return nil
}

// Release releases reserved stock (e.g., when order is cancelled)
func (i *InventoryItem) Release(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if i.ReservedQuantity < quantity {
		return ErrInvalidReleaseQuantity
	}

	i.ReservedQuantity -= quantity
	i.UpdatedAt = time.Now()

	return nil
}

// Fulfill fulfills an order (removes from both total and reserved)
func (i *InventoryItem) Fulfill(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if i.ReservedQuantity < quantity {
		return ErrNotEnoughReserved
	}

	if i.Quantity < quantity {
		return ErrInsufficientStock
	}

	i.Quantity -= quantity
	i.ReservedQuantity -= quantity
	i.UpdatedAt = time.Now()

	return nil
}

// AddStock adds stock (e.g., from purchase order)
func (i *InventoryItem) AddStock(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	newQuantity := i.Quantity + quantity
	if newQuantity > i.MaxStockLevel {
		return ErrStockLevelExceeded
	}

	i.Quantity = newQuantity
	i.UpdatedAt = time.Now()

	return nil
}

// RemoveStock removes stock (e.g., damaged goods)
func (i *InventoryItem) RemoveStock(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if i.AvailableQuantity() < quantity {
		return ErrInsufficientStock
	}

	i.Quantity -= quantity
	i.UpdatedAt = time.Now()

	return nil
}

// AdjustStock adjusts stock to a specific quantity
func (i *InventoryItem) AdjustStock(newQuantity int) error {
	if newQuantity < 0 {
		return ErrInvalidQuantity
	}

	if newQuantity < i.ReservedQuantity {
		return errors.New("cannot adjust below reserved quantity")
	}

	if newQuantity > i.MaxStockLevel {
		return ErrStockLevelExceeded
	}

	i.Quantity = newQuantity
	i.UpdatedAt = time.Now()

	return nil
}

// NeedsReorder checks if stock needs reordering
func (i *InventoryItem) NeedsReorder() bool {
	return i.AvailableQuantity() <= i.MinStockLevel
}

// IsOverStocked checks if stock exceeds maximum level
func (i *InventoryItem) IsOverStocked() bool {
	return i.Quantity > i.MaxStockLevel
}

// SetStockLevels sets min/max stock levels
func (i *InventoryItem) SetStockLevels(minLevel, maxLevel int) error {
	if minLevel < 0 || maxLevel < 0 {
		return errors.New("stock levels cannot be negative")
	}

	if minLevel >= maxLevel {
		return errors.New("min level must be less than max level")
	}

	i.MinStockLevel = minLevel
	i.MaxStockLevel = maxLevel
	i.UpdatedAt = time.Now()

	return nil
}

// SetLocation sets warehouse location
func (i *InventoryItem) SetLocation(bin, aisle, shelf string) {
	i.Bin = &bin
	i.Aisle = &aisle
	i.Shelf = &shelf
	i.UpdatedAt = time.Now()
}

// ============================================================================
// InventoryMovement Entity (history tracking)
// ============================================================================

// InventoryMovement represents a stock movement
type InventoryMovement struct {
	ID          uuid.UUID
	InventoryID uuid.UUID

	MovementType MovementType
	Quantity     int

	// Reference to what caused this movement
	ReferenceType string    // "order", "return", "adjustment", "transfer"
	ReferenceID   uuid.UUID

	Notes  string
	UserID *uuid.UUID // Who made the movement

	CreatedAt time.Time
}

// MovementType represents type of inventory movement
type MovementType string

const (
	MovementTypeIn         MovementType = "in"          // Stock received
	MovementTypeOut        MovementType = "out"         // Stock sold
	MovementTypeReserve    MovementType = "reserve"     // Stock reserved
	MovementTypeRelease    MovementType = "release"     // Reservation released
	MovementTypeAdjustment MovementType = "adjustment"  // Manual adjustment
	MovementTypeTransfer   MovementType = "transfer"    // Transfer between warehouses
	MovementTypeDamaged    MovementType = "damaged"     // Damaged goods
	MovementTypeReturn     MovementType = "return"      // Customer return
)

// NewInventoryMovement creates a new InventoryMovement
func NewInventoryMovement(
	inventoryID uuid.UUID,
	movementType MovementType,
	quantity int,
	referenceType string,
	referenceID uuid.UUID,
	notes string,
	userID *uuid.UUID,
) *InventoryMovement {
	return &InventoryMovement{
		ID:            uuid.New(),
		InventoryID:   inventoryID,
		MovementType:  movementType,
		Quantity:      quantity,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		Notes:         notes,
		UserID:        userID,
		CreatedAt:     time.Now(),
	}
}

// ============================================================================
// Repository Interfaces
// ============================================================================

// WarehouseRepository defines methods for warehouse persistence
type WarehouseRepository interface {
	Create(warehouse *Warehouse) error
	FindByID(id uuid.UUID) (*Warehouse, error)
	FindByCode(code string) (*Warehouse, error)
	Update(warehouse *Warehouse) error
	Delete(id uuid.UUID) error
	List(filter WarehouseFilter) ([]*Warehouse, int, error)
	ListActive() ([]*Warehouse, error)
}

// WarehouseFilter represents filter criteria for warehouses
type WarehouseFilter struct {
	IsActive *bool
	Search   string

	Limit  int
	Offset int

	SortBy    string // "name", "priority", "created_at"
	SortOrder string // "asc", "desc"
}

// InventoryRepository defines methods for inventory persistence
type InventoryRepository interface {
	Create(item *InventoryItem) error
	FindByID(id uuid.UUID) (*InventoryItem, error)
	FindByProductAndWarehouse(productID, warehouseID uuid.UUID) (*InventoryItem, error)
	FindByProduct(productID uuid.UUID) ([]*InventoryItem, error)
	Update(item *InventoryItem) error
	Delete(id uuid.UUID) error

	// Bulk operations
	Reserve(productID uuid.UUID, quantity int) error
	Release(productID uuid.UUID, quantity int) error
	
	// Get total stock across all warehouses
	GetTotalStock(productID uuid.UUID) (int, error)
	GetAvailableStock(productID uuid.UUID) (int, error)

	// Get items that need reordering
	FindItemsNeedingReorder() ([]*InventoryItem, error)
}

// MovementRepository defines methods for inventory movement persistence
type MovementRepository interface {
	Create(movement *InventoryMovement) error
	FindByID(id uuid.UUID) (*InventoryMovement, error)
	FindByInventory(inventoryID uuid.UUID, filter MovementFilter) ([]*InventoryMovement, int, error)
	FindByProduct(productID uuid.UUID, filter MovementFilter) ([]*InventoryMovement, int, error)
}

// MovementFilter represents filter criteria for movements
type MovementFilter struct {
	MovementType *MovementType
	DateFrom     *time.Time
	DateTo       *time.Time

	Limit  int
	Offset int

	SortBy    string // "created_at", "quantity"
	SortOrder string // "asc", "desc"
}

// ============================================================================
// Domain Services
// ============================================================================

// StockAllocationService handles stock allocation logic
type StockAllocationService interface {
	// AllocateStock finds best warehouse to allocate stock from
	AllocateStock(productID uuid.UUID, quantity int) (warehouseID uuid.UUID, err error)

	// AllocateMultiple allocates stock for multiple products
	AllocateMultiple(items []AllocationRequest) ([]AllocationResult, error)
}

// AllocationRequest represents a stock allocation request
type AllocationRequest struct {
	ProductID uuid.UUID
	Quantity  int
}

// AllocationResult represents a stock allocation result
type AllocationResult struct {
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	Quantity    int
	Success     bool
	Error       error
}

// ============================================================================
// Domain Events
// ============================================================================

// StockReserved event
type StockReserved struct {
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	Quantity    int
	OrderID     uuid.UUID
	Timestamp   time.Time
}

// StockReleased event
type StockReleased struct {
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	Quantity    int
	OrderID     uuid.UUID
	Timestamp   time.Time
}

// StockFulfilled event
type StockFulfilled struct {
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	Quantity    int
	OrderID     uuid.UUID
	Timestamp   time.Time
}

// LowStockAlert event
type LowStockAlert struct {
	ProductID       uuid.UUID
	WarehouseID     uuid.UUID
	CurrentStock    int
	MinStockLevel   int
	Timestamp       time.Time
}

// StockAdjusted event
type StockAdjusted struct {
	ProductID   uuid.UUID
	WarehouseID uuid.UUID
	OldQuantity int
	NewQuantity int
	Reason      string
	UserID      *uuid.UUID
	Timestamp   time.Time
}