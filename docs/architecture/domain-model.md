# 🎯 Domain Model - AutoParts Platform

## Domain-Driven Design (DDD) Architecture

### Bounded Contexts

```
┌─────────────────────────────────────────────────────────────────┐
│                    AUTOPARTS PLATFORM                            │
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   CATALOG    │  │    ORDER     │  │     USER     │          │
│  │   CONTEXT    │  │   CONTEXT    │  │   CONTEXT    │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │  INVENTORY   │  │    SEARCH    │  │  ANALYTICS   │          │
│  │   CONTEXT    │  │   CONTEXT    │  │   CONTEXT    │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐                             │
│  │   PAYMENT    │  │ NOTIFICATION │                             │
│  │   CONTEXT    │  │   CONTEXT    │                             │
│  └──────────────┘  └──────────────┘                             │
└─────────────────────────────────────────────────────────────────┘
```

---

## 1️⃣ CATALOG CONTEXT

### Aggregate: Product

**Aggregate Root**: Product  
**Entities**: ProductVariant, ProductImage, ProductReview  
**Value Objects**: SKU, Price, ProductName, Dimensions, Weight

```go
// Domain Model
type Product struct {
    // Identity
    ID        ProductID
    SKU       SKU
    
    // Basic Info
    Name        ProductName      // Multi-language
    Description ProductDescription
    Brand       BrandID
    Category    CategoryID
    
    // Pricing
    Price        Price
    ComparePrice *Price  // Optional old price
    Cost         *Price  // Cost price (for analytics)
    
    // Physical
    Weight     Weight
    Dimensions Dimensions
    
    // Media
    Images []ProductImage
    
    // Meta
    Specifications Specifications // JSON
    Tags          []Tag
    
    // Status
    IsActive      bool
    IsPublished   bool
    PublishedAt   *time.Time
    
    // Inventory (read model)
    TotalStock    int
    ReservedStock int
    
    // Timestamps
    CreatedAt time.Time
    UpdatedAt time.Time
}

// Value Objects
type SKU struct {
    Value string // Format: "BRK-001234"
}

type Price struct {
    Amount   decimal.Decimal
    Currency string // ISO 4217
}

type ProductName struct {
    Translations map[Language]string
}

type Dimensions struct {
    Length decimal.Decimal
    Width  decimal.Decimal
    Height decimal.Decimal
    Unit   string // "cm", "in"
}

type Weight struct {
    Value decimal.Decimal
    Unit  string // "kg", "lb"
}

// Business Rules
func (p *Product) CanBePurchased() bool {
    return p.IsActive && 
           p.IsPublished && 
           p.AvailableStock() > 0
}

func (p *Product) AvailableStock() int {
    return p.TotalStock - p.ReservedStock
}

func (p *Product) ApplyDiscount(percentage int) error {
    if percentage < 0 || percentage > 100 {
        return ErrInvalidDiscountPercentage
    }
    
    discountAmount := p.Price.Amount.Mul(decimal.NewFromInt(int64(percentage))).Div(decimal.NewFromInt(100))
    p.ComparePrice = &p.Price
    p.Price.Amount = p.Price.Amount.Sub(discountAmount)
    
    return nil
}
```

### Aggregate: Category

**Aggregate Root**: Category  
**Entities**: None  
**Value Objects**: CategoryName, Slug

```go
type Category struct {
    ID       CategoryID
    ParentID *CategoryID // For tree structure
    
    Name     CategoryName
    Slug     Slug
    
    Image    *ImageURL
    Icon     *IconName
    
    SortOrder int
    IsActive  bool
    
    CreatedAt time.Time
    UpdatedAt time.Time
}

type CategoryName struct {
    Translations map[Language]string
}

type Slug struct {
    Value string // URL-friendly: "engine-parts"
}

// Business Rules
func (c *Category) IsRoot() bool {
    return c.ParentID == nil
}

func (c *Category) GetFullPath(repo CategoryRepository) ([]Category, error) {
    // Returns: Root → Parent → Current
    // Example: Vehicles → Engine → Filters
}
```

### Aggregate: Brand

```go
type Brand struct {
    ID      BrandID
    Name    string
    LogoURL *string
    Country *CountryCode
    
    IsActive bool
    
    CreatedAt time.Time
}

type CountryCode struct {
    Value string // ISO 3166-1 alpha-2: "US", "DE", "JP"
}
```

---

## 2️⃣ ORDER CONTEXT

### Aggregate: Cart

**Aggregate Root**: Cart  
**Entities**: CartItem  
**Value Objects**: CartID, SessionID

```go
type Cart struct {
    ID        CartID
    UserID    *UserID   // Null for guests
    SessionID SessionID // For guest carts
    
    Items []CartItem
    
    CreatedAt time.Time
    UpdatedAt time.Time
    ExpiresAt time.Time // Guest carts expire
}

type CartItem struct {
    ID        CartItemID
    ProductID ProductID
    SKU       SKU
    
    Quantity int
    Price    Price // Frozen at add time
    
    AddedAt time.Time
}

// Business Rules
func (c *Cart) AddItem(product Product, quantity int) error {
    if quantity <= 0 {
        return ErrInvalidQuantity
    }
    
    if !product.CanBePurchased() {
        return ErrProductNotAvailable
    }
    
    if product.AvailableStock() < quantity {
        return ErrInsufficientStock
    }
    
    // Check if item already exists
    for i, item := range c.Items {
        if item.ProductID == product.ID {
            c.Items[i].Quantity += quantity
            c.UpdatedAt = time.Now()
            return nil
        }
    }
    
    // Add new item
    c.Items = append(c.Items, CartItem{
        ProductID: product.ID,
        SKU:       product.SKU,
        Quantity:  quantity,
        Price:     product.Price,
        AddedAt:   time.Now(),
    })
    
    c.UpdatedAt = time.Now()
    return nil
}

func (c *Cart) CalculateTotal() Price {
    total := decimal.Zero
    for _, item := range c.Items {
        itemTotal := item.Price.Amount.Mul(decimal.NewFromInt(int64(item.Quantity)))
        total = total.Add(itemTotal)
    }
    
    return Price{
        Amount:   total,
        Currency: "USD",
    }
}

func (c *Cart) IsEmpty() bool {
    return len(c.Items) == 0
}

func (c *Cart) ItemCount() int {
    count := 0
    for _, item := range c.Items {
        count += item.Quantity
    }
    return count
}
```

### Aggregate: Order

**Aggregate Root**: Order  
**Entities**: OrderItem, OrderStatusHistory  
**Value Objects**: OrderNumber, Address, PaymentInfo

```go
type Order struct {
    ID          OrderID
    OrderNumber OrderNumber // Human-readable: "ORD-2024-001234"
    UserID      UserID
    
    // Items
    Items []OrderItem
    
    // Status
    Status        OrderStatus
    StatusHistory []OrderStatusHistory
    
    // Pricing
    Subtotal     Price
    ShippingCost Price
    Tax          Price
    Discount     Price
    Total        Price
    
    // Addresses
    ShippingAddress Address
    BillingAddress  Address
    
    // Payment
    PaymentMethod PaymentMethod
    PaymentStatus PaymentStatus
    PaymentInfo   *PaymentInfo
    
    // Fulfillment
    ShippingMethod ShippingMethod
    TrackingNumber *string
    
    // Notes
    CustomerNotes *string
    InternalNotes *string
    
    // Timestamps
    CreatedAt   time.Time
    UpdatedAt   time.Time
    PaidAt      *time.Time
    ShippedAt   *time.Time
    DeliveredAt *time.Time
    CancelledAt *time.Time
}

type OrderItem struct {
    ID        OrderItemID
    ProductID ProductID
    SKU       SKU
    
    Name     string
    Quantity int
    Price    Price // Frozen price
    
    // Fulfillment
    WarehouseID     *WarehouseID
    FulfillmentStatus FulfillmentStatus
}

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

type Address struct {
    FirstName   string
    LastName    string
    Company     *string
    AddressLine1 string
    AddressLine2 *string
    City        string
    State       string
    PostalCode  string
    Country     CountryCode
    Phone       string
}

type PaymentMethod string
const (
    PaymentMethodCard       PaymentMethod = "card"
    PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
    PaymentMethodCOD        PaymentMethod = "cash_on_delivery"
)

// Business Rules
func (o *Order) CanBeCancelled() bool {
    return o.Status == OrderStatusPending || 
           o.Status == OrderStatusPaid
}

func (o *Order) Cancel(reason string) error {
    if !o.CanBeCancelled() {
        return ErrOrderCannotBeCancelled
    }
    
    o.Status = OrderStatusCancelled
    o.CancelledAt = timePtr(time.Now())
    
    o.addStatusHistory(OrderStatusCancelled, reason)
    
    return nil
}

func (o *Order) MarkAsPaid(paymentInfo PaymentInfo) error {
    if o.Status != OrderStatusPending {
        return ErrInvalidOrderState
    }
    
    o.Status = OrderStatusPaid
    o.PaymentStatus = PaymentStatusPaid
    o.PaymentInfo = &paymentInfo
    o.PaidAt = timePtr(time.Now())
    
    o.addStatusHistory(OrderStatusPaid, "Payment confirmed")
    
    return nil
}

func (o *Order) MarkAsShipped(trackingNumber string) error {
    if o.Status != OrderStatusProcessing {
        return ErrInvalidOrderState
    }
    
    o.Status = OrderStatusShipped
    o.TrackingNumber = &trackingNumber
    o.ShippedAt = timePtr(time.Now())
    
    o.addStatusHistory(OrderStatusShipped, "Order shipped")
    
    return nil
}

func (o *Order) addStatusHistory(status OrderStatus, note string) {
    o.StatusHistory = append(o.StatusHistory, OrderStatusHistory{
        Status:    status,
        Note:      note,
        CreatedAt: time.Now(),
    })
}
```

---

## 3️⃣ USER CONTEXT

### Aggregate: User

**Aggregate Root**: User  
**Entities**: Address, PaymentMethod  
**Value Objects**: Email, Password, PhoneNumber

```go
type User struct {
    ID UserID
    
    // Identity
    Email         Email
    PasswordHash  PasswordHash
    EmailVerified bool
    
    // Profile
    FirstName string
    LastName  string
    Phone     *PhoneNumber
    
    // Security
    Role              Role
    TwoFactorEnabled  bool
    TwoFactorSecret   *string
    
    // Preferences
    Language          Language
    Currency          string
    NewsletterEnabled bool
    
    // Status
    IsActive  bool
    IsBlocked bool
    BlockedReason *string
    
    // Metadata
    LastLoginAt *time.Time
    LastLoginIP *string
    
    // Timestamps
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Role string
const (
    RoleCustomer Role = "customer"
    RoleManager  Role = "manager"
    RoleAdmin    Role = "admin"
    RoleSuperAdmin Role = "superadmin"
)

type Email struct {
    Value string
}

type PasswordHash struct {
    Hash string // bcrypt hash
}

type PhoneNumber struct {
    CountryCode string
    Number      string
}

// Business Rules
func (u *User) HasRole(role Role) bool {
    return u.Role == role
}

func (u *User) HasPermission(permission Permission) bool {
    // Role hierarchy
    rolePermissions := map[Role][]Permission{
        RoleCustomer: {
            PermissionViewCatalog,
            PermissionCreateOrder,
            PermissionViewOwnOrders,
        },
        RoleManager: {
            PermissionViewCatalog,
            PermissionManageProducts,
            PermissionViewAllOrders,
            PermissionProcessOrders,
        },
        RoleAdmin: {
            // All permissions
        },
    }
    
    permissions, exists := rolePermissions[u.Role]
    if !exists {
        return false
    }
    
    for _, p := range permissions {
        if p == permission {
            return true
        }
    }
    
    return false
}

func (u *User) VerifyEmail() {
    u.EmailVerified = true
    u.UpdatedAt = time.Now()
}

func (u *User) ChangePassword(oldPassword, newPassword string) error {
    // Verify old password
    if !u.PasswordHash.Verify(oldPassword) {
        return ErrInvalidPassword
    }
    
    // Hash new password
    hash, err := HashPassword(newPassword)
    if err != nil {
        return err
    }
    
    u.PasswordHash = hash
    u.UpdatedAt = time.Now()
    
    return nil
}
```

---

## 4️⃣ INVENTORY CONTEXT

### Aggregate: Warehouse

```go
type Warehouse struct {
    ID   WarehouseID
    Name string
    
    Address Address
    
    IsActive bool
    Priority int // For allocation
    
    CreatedAt time.Time
}
```

### Aggregate: InventoryItem

```go
type InventoryItem struct {
    ID          InventoryItemID
    ProductID   ProductID
    WarehouseID WarehouseID
    
    // Stock
    Quantity        int
    ReservedQuantity int
    MinStockLevel   int // Alert threshold
    MaxStockLevel   int
    
    // Location
    Bin     *string // Warehouse bin location
    Aisle   *string
    Shelf   *string
    
    UpdatedAt time.Time
}

// Business Rules
func (i *InventoryItem) AvailableQuantity() int {
    return i.Quantity - i.ReservedQuantity
}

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

func (i *InventoryItem) Fulfill(quantity int) error {
    if quantity <= 0 {
        return ErrInvalidQuantity
    }
    
    if i.ReservedQuantity < quantity {
        return ErrNotEnoughReserved
    }
    
    i.Quantity -= quantity
    i.ReservedQuantity -= quantity
    i.UpdatedAt = time.Now()
    
    return nil
}

func (i *InventoryItem) NeedsReorder() bool {
    return i.AvailableQuantity() <= i.MinStockLevel
}
```

---

## 5️⃣ SEARCH CONTEXT

### Read Model: ProductSearchDocument

```go
type ProductSearchDocument struct {
    ID          string
    SKU         string
    Name        map[string]string // i18n
    Description map[string]string
    
    BrandID   string
    BrandName string
    
    CategoryID   string
    CategoryName string
    CategoryPath []string // ["Vehicles", "Engine", "Filters"]
    
    Price    float64
    Currency string
    
    Images []string
    
    Specifications map[string]interface{}
    
    InStock         bool
    AvailableStock  int
    
    Tags []string
    
    // Compatibility
    CompatibleVehicles []VehicleInfo
    
    // Metrics
    ViewCount     int
    OrderCount    int
    Rating        float64
    ReviewCount   int
    
    CreatedAt time.Time
    UpdatedAt time.Time
}

type VehicleInfo struct {
    Make       string
    Model      string
    YearFrom   int
    YearTo     int
    EngineType string
}
```

---

## 🔄 Domain Events

```go
// Product Events
type ProductCreatedEvent struct {
    ProductID ProductID
    Timestamp time.Time
}

type ProductPriceChangedEvent struct {
    ProductID ProductID
    OldPrice  Price
    NewPrice  Price
    Timestamp time.Time
}

type ProductStockChangedEvent struct {
    ProductID    ProductID
    WarehouseID  WarehouseID
    OldQuantity  int
    NewQuantity  int
    Timestamp    time.Time
}

// Order Events
type OrderCreatedEvent struct {
    OrderID   OrderID
    UserID    UserID
    Total     Price
    Timestamp time.Time
}

type OrderPaidEvent struct {
    OrderID      OrderID
    PaymentInfo  PaymentInfo
    Timestamp    time.Time
}

type OrderShippedEvent struct {
    OrderID        OrderID
    TrackingNumber string
    Timestamp      time.Time
}

// User Events
type UserRegisteredEvent struct {
    UserID    UserID
    Email     Email
    Timestamp time.Time
}

type UserEmailVerifiedEvent struct {
    UserID    UserID
    Timestamp time.Time
}
```

---

## 📊 Repositories (Interfaces)

```go
// Product Repository
type ProductRepository interface {
    Save(ctx context.Context, product *Product) error
    FindByID(ctx context.Context, id ProductID) (*Product, error)
    FindBySKU(ctx context.Context, sku SKU) (*Product, error)
    FindAll(ctx context.Context, filter ProductFilter) ([]*Product, error)
    Delete(ctx context.Context, id ProductID) error
}

// Order Repository
type OrderRepository interface {
    Save(ctx context.Context, order *Order) error
    FindByID(ctx context.Context, id OrderID) (*Order, error)
    FindByOrderNumber(ctx context.Context, number OrderNumber) (*Order, error)
    FindByUserID(ctx context.Context, userID UserID, filter OrderFilter) ([]*Order, error)
    UpdateStatus(ctx context.Context, id OrderID, status OrderStatus) error
}

// User Repository
type UserRepository interface {
    Save(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id UserID) (*User, error)
    FindByEmail(ctx context.Context, email Email) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id UserID) error
}

// Inventory Repository
type InventoryRepository interface {
    Save(ctx context.Context, item *InventoryItem) error
    FindByProductAndWarehouse(ctx context.Context, productID ProductID, warehouseID WarehouseID) (*InventoryItem, error)
    FindByProduct(ctx context.Context, productID ProductID) ([]*InventoryItem, error)
    Reserve(ctx context.Context, productID ProductID, quantity int) error
    Release(ctx context.Context, productID ProductID, quantity int) error
}
