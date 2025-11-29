package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Order errors
var (
	ErrInvalidOrderNumber      = errors.New("invalid order number")
	ErrOrderCannotBeCancelled  = errors.New("order cannot be cancelled")
	ErrOrderCannotBeRefunded   = errors.New("order cannot be refunded")
	ErrInvalidOrderState       = errors.New("invalid order state")
	ErrEmptyOrder              = errors.New("order has no items")
	ErrInvalidQuantity         = errors.New("invalid quantity")
	ErrInvalidOrderStatus      = errors.New("invalid order status")
)

// Order represents a customer order
type Order struct {
	// Identity
	ID          uuid.UUID
	OrderNumber OrderNumber
	UserID      uuid.UUID

	// Items
	Items []OrderItem

	// Status
	Status           OrderStatus
	PaymentStatus    PaymentStatus
	FulfillmentStatus FulfillmentStatus
	StatusHistory    []StatusHistoryEntry

	// Pricing
	Subtotal     decimal.Decimal
	ShippingCost decimal.Decimal
	Tax          decimal.Decimal
	Discount     decimal.Decimal
	Total        decimal.Decimal
	Currency     string // ISO 4217

	// Addresses
	ShippingAddress Address
	BillingAddress  Address

	// Payment
	PaymentMethod        PaymentMethod
	PaymentProvider      string
	PaymentTransactionID *string

	// Shipping
	ShippingMethod ShippingMethod
	TrackingNumber *string
	Carrier        *string

	// Notes
	CustomerNotes *string
	InternalNotes *string

	// Metadata
	IPAddress *string
	UserAgent *string

	// Timestamps
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PaidAt      *time.Time
	ShippedAt   *time.Time
	DeliveredAt *time.Time
	CancelledAt *time.Time
}

// ============================================================================
// Value Objects
// ============================================================================

// OrderNumber represents a human-readable order number
type OrderNumber struct {
	Value string // Format: "ORD-2024-001234"
}

// NewOrderNumber creates a new OrderNumber
func NewOrderNumber() OrderNumber {
	// Generate order number with timestamp
	timestamp := time.Now().Format("20060102")
	random := uuid.New().String()[:8]
	return OrderNumber{
		Value: fmt.Sprintf("ORD-%s-%s", timestamp, random),
	}
}

// String returns string representation
func (n OrderNumber) String() string {
	return n.Value
}

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusPaid       OrderStatus = "paid"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

// IsValid checks if status is valid
func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPending, OrderStatusPaid, OrderStatusProcessing,
		OrderStatusShipped, OrderStatusDelivered, OrderStatusCancelled,
		OrderStatusRefunded:
		return true
	default:
		return false
	}
}

// PaymentStatus represents payment status
type PaymentStatus string

const (
	PaymentStatusPending          PaymentStatus = "pending"
	PaymentStatusPaid             PaymentStatus = "paid"
	PaymentStatusFailed           PaymentStatus = "failed"
	PaymentStatusRefunded         PaymentStatus = "refunded"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

// FulfillmentStatus represents fulfillment status
type FulfillmentStatus string

const (
	FulfillmentStatusPending   FulfillmentStatus = "pending"
	FulfillmentStatusAllocated FulfillmentStatus = "allocated"
	FulfillmentStatusPicked    FulfillmentStatus = "picked"
	FulfillmentStatusPacked    FulfillmentStatus = "packed"
	FulfillmentStatusShipped   FulfillmentStatus = "shipped"
	FulfillmentStatusDelivered FulfillmentStatus = "delivered"
	FulfillmentStatusCancelled FulfillmentStatus = "cancelled"
)

// PaymentMethod represents payment method
type PaymentMethod string

const (
	PaymentMethodCard         PaymentMethod = "card"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodCOD          PaymentMethod = "cash_on_delivery"
	PaymentMethodPayPal       PaymentMethod = "paypal"
)

// ShippingMethod represents shipping method
type ShippingMethod string

const (
	ShippingMethodStandard ShippingMethod = "standard"
	ShippingMethodExpress  ShippingMethod = "express"
	ShippingMethodOvernight ShippingMethod = "overnight"
)

// Address represents a shipping/billing address
type Address struct {
	FirstName    string
	LastName     string
	Company      *string
	AddressLine1 string
	AddressLine2 *string
	City         string
	State        string
	PostalCode   string
	Country      string // ISO 3166-1 alpha-2
	Phone        string
}

// FullName returns full name
func (a Address) FullName() string {
	return a.FirstName + " " + a.LastName
}

// StatusHistoryEntry represents a status change entry
type StatusHistoryEntry struct {
	Status    OrderStatus
	Note      string
	UserID    *uuid.UUID // Who made the change
	CreatedAt time.Time
}

// ============================================================================
// Order Item Entity
// ============================================================================

// OrderItem represents an item in an order
type OrderItem struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	SKU       string
	Name      string
	Quantity  int
	Price     decimal.Decimal // Price at the time of order

	// Fulfillment
	WarehouseID       *uuid.UUID
	FulfillmentStatus FulfillmentStatus
}

// NewOrderItem creates a new OrderItem
func NewOrderItem(productID uuid.UUID, sku, name string, quantity int, price decimal.Decimal) OrderItem {
	return OrderItem{
		ID:                uuid.New(),
		ProductID:         productID,
		SKU:               sku,
		Name:              name,
		Quantity:          quantity,
		Price:             price,
		FulfillmentStatus: FulfillmentStatusPending,
	}
}

// Subtotal calculates item subtotal
func (i OrderItem) Subtotal() decimal.Decimal {
	return i.Price.Mul(decimal.NewFromInt(int64(i.Quantity)))
}

// ============================================================================
// Business Logic Methods
// ============================================================================

// NewOrder creates a new Order
func NewOrder(
	userID uuid.UUID,
	items []OrderItem,
	shippingAddress, billingAddress Address,
	shippingMethod ShippingMethod,
	paymentMethod PaymentMethod,
) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	now := time.Now()
	order := &Order{
		ID:                uuid.New(),
		OrderNumber:       NewOrderNumber(),
		UserID:            userID,
		Items:             items,
		Status:            OrderStatusPending,
		PaymentStatus:     PaymentStatusPending,
		FulfillmentStatus: FulfillmentStatusPending,
		ShippingAddress:   shippingAddress,
		BillingAddress:    billingAddress,
		ShippingMethod:    shippingMethod,
		PaymentMethod:     paymentMethod,
		Currency:          "USD",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Calculate totals
	order.calculateTotals()

	// Add initial status history
	order.addStatusHistory(OrderStatusPending, "Order created", nil)

	return order, nil
}

// calculateTotals calculates order totals
func (o *Order) calculateTotals() {
	// Calculate subtotal
	o.Subtotal = decimal.Zero
	for _, item := range o.Items {
		o.Subtotal = o.Subtotal.Add(item.Subtotal())
	}

	// Calculate shipping cost (simplified - should use shipping service)
	switch o.ShippingMethod {
	case ShippingMethodStandard:
		o.ShippingCost = decimal.NewFromFloat(5.99)
	case ShippingMethodExpress:
		o.ShippingCost = decimal.NewFromFloat(14.99)
	case ShippingMethodOvernight:
		o.ShippingCost = decimal.NewFromFloat(24.99)
	default:
		o.ShippingCost = decimal.Zero
	}

	// Free shipping for orders over $100
	if o.Subtotal.GreaterThan(decimal.NewFromInt(100)) {
		o.ShippingCost = decimal.Zero
	}

	// Calculate tax (simplified - should use tax service)
	taxRate := decimal.NewFromFloat(0.10) // 10% tax
	o.Tax = o.Subtotal.Mul(taxRate)

	// Calculate total
	o.Total = o.Subtotal.
		Add(o.ShippingCost).
		Add(o.Tax).
		Sub(o.Discount)
}

// AddItem adds an item to the order
func (o *Order) AddItem(item OrderItem) error {
	if item.Quantity <= 0 {
		return ErrInvalidQuantity
	}

	o.Items = append(o.Items, item)
	o.calculateTotals()
	o.UpdatedAt = time.Now()

	return nil
}

// RemoveItem removes an item from the order
func (o *Order) RemoveItem(itemID uuid.UUID) error {
	for i, item := range o.Items {
		if item.ID == itemID {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			o.calculateTotals()
			o.UpdatedAt = time.Now()
			return nil
		}
	}
	return errors.New("item not found")
}

// ApplyDiscount applies a discount to the order
func (o *Order) ApplyDiscount(amount decimal.Decimal) error {
	if amount.IsNegative() {
		return errors.New("discount amount cannot be negative")
	}

	if amount.GreaterThan(o.Subtotal) {
		return errors.New("discount cannot exceed subtotal")
	}

	o.Discount = amount
	o.calculateTotals()
	o.UpdatedAt = time.Now()

	return nil
}

// CanBeCancelled checks if order can be cancelled
func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusPending ||
		o.Status == OrderStatusPaid ||
		o.Status == OrderStatusProcessing
}

// Cancel cancels the order
func (o *Order) Cancel(reason string, userID *uuid.UUID) error {
	if !o.CanBeCancelled() {
		return ErrOrderCannotBeCancelled
	}

	now := time.Now()
	o.Status = OrderStatusCancelled
	o.CancelledAt = &now
	o.UpdatedAt = now

	o.addStatusHistory(OrderStatusCancelled, reason, userID)

	return nil
}

// MarkAsPaid marks order as paid
func (o *Order) MarkAsPaid(transactionID, provider string) error {
	if o.Status != OrderStatusPending {
		return ErrInvalidOrderState
	}

	now := time.Now()
	o.Status = OrderStatusPaid
	o.PaymentStatus = PaymentStatusPaid
	o.PaymentTransactionID = &transactionID
	o.PaymentProvider = provider
	o.PaidAt = &now
	o.UpdatedAt = now

	o.addStatusHistory(OrderStatusPaid, "Payment confirmed", nil)

	return nil
}

// MarkAsProcessing marks order as processing
func (o *Order) MarkAsProcessing(userID *uuid.UUID) error {
	if o.Status != OrderStatusPaid {
		return ErrInvalidOrderState
	}

	o.Status = OrderStatusProcessing
	o.FulfillmentStatus = FulfillmentStatusAllocated
	o.UpdatedAt = time.Now()

	o.addStatusHistory(OrderStatusProcessing, "Order is being processed", userID)

	return nil
}

// MarkAsShipped marks order as shipped
func (o *Order) MarkAsShipped(trackingNumber, carrier string, userID *uuid.UUID) error {
	if o.Status != OrderStatusProcessing {
		return ErrInvalidOrderState
	}

	now := time.Now()
	o.Status = OrderStatusShipped
	o.FulfillmentStatus = FulfillmentStatusShipped
	o.TrackingNumber = &trackingNumber
	o.Carrier = &carrier
	o.ShippedAt = &now
	o.UpdatedAt = now

	note := fmt.Sprintf("Order shipped via %s. Tracking: %s", carrier, trackingNumber)
	o.addStatusHistory(OrderStatusShipped, note, userID)

	return nil
}

// MarkAsDelivered marks order as delivered
func (o *Order) MarkAsDelivered(userID *uuid.UUID) error {
	if o.Status != OrderStatusShipped {
		return ErrInvalidOrderState
	}

	now := time.Now()
	o.Status = OrderStatusDelivered
	o.FulfillmentStatus = FulfillmentStatusDelivered
	o.DeliveredAt = &now
	o.UpdatedAt = now

	o.addStatusHistory(OrderStatusDelivered, "Order delivered", userID)

	return nil
}

// CanBeRefunded checks if order can be refunded
func (o *Order) CanBeRefunded() bool {
	return o.Status == OrderStatusDelivered &&
		o.PaymentStatus == PaymentStatusPaid
}

// Refund refunds the order
func (o *Order) Refund(reason string, userID *uuid.UUID) error {
	if !o.CanBeRefunded() {
		return ErrOrderCannotBeRefunded
	}

	o.Status = OrderStatusRefunded
	o.PaymentStatus = PaymentStatusRefunded
	o.UpdatedAt = time.Now()

	o.addStatusHistory(OrderStatusRefunded, reason, userID)

	return nil
}

// addStatusHistory adds a status history entry
func (o *Order) addStatusHistory(status OrderStatus, note string, userID *uuid.UUID) {
	entry := StatusHistoryEntry{
		Status:    status,
		Note:      note,
		UserID:    userID,
		CreatedAt: time.Now(),
	}
	o.StatusHistory = append(o.StatusHistory, entry)
}

// UpdateCustomerNotes updates customer notes
func (o *Order) UpdateCustomerNotes(notes string) {
	o.CustomerNotes = &notes
	o.UpdatedAt = time.Now()
}

// UpdateInternalNotes updates internal notes
func (o *Order) UpdateInternalNotes(notes string) {
	o.InternalNotes = &notes
	o.UpdatedAt = time.Now()
}

// ItemCount returns total number of items
func (o *Order) ItemCount() int {
	count := 0
	for _, item := range o.Items {
		count += item.Quantity
	}
	return count
}

// ============================================================================
// Repository Interface
// ============================================================================

// Repository defines methods for order persistence
type Repository interface {
	// Create creates a new order
	Create(order *Order) error

	// FindByID finds an order by ID
	FindByID(id uuid.UUID) (*Order, error)

	// FindByOrderNumber finds an order by order number
	FindByOrderNumber(orderNumber OrderNumber) (*Order, error)

	// FindByUserID finds orders by user ID
	FindByUserID(userID uuid.UUID, filter OrderFilter) ([]*Order, int, error)

	// Update updates an order
	Update(order *Order) error

	// UpdateStatus updates order status
	UpdateStatus(id uuid.UUID, status OrderStatus) error

	// List lists orders with filters
	List(filter OrderFilter) ([]*Order, int, error)
}

// OrderFilter represents filter criteria for listing orders
type OrderFilter struct {
	UserID            *uuid.UUID
	Status            *OrderStatus
	PaymentStatus     *PaymentStatus
	FulfillmentStatus *FulfillmentStatus

	// Date range
	CreatedFrom *time.Time
	CreatedTo   *time.Time

	// Search
	OrderNumber string
	CustomerEmail string

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "created_at", "total", "status"
	SortOrder string // "asc", "desc"
}