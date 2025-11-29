package user

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// User errors
var (
	ErrInvalidEmail           = errors.New("invalid email address")
	ErrInvalidPassword        = errors.New("invalid password")
	ErrPasswordTooShort       = errors.New("password must be at least 8 characters")
	ErrPasswordMismatch       = errors.New("password does not match")
	ErrUserNotActive          = errors.New("user is not active")
	ErrUserBlocked            = errors.New("user is blocked")
	ErrEmailNotVerified       = errors.New("email not verified")
	ErrInvalidPhoneNumber     = errors.New("invalid phone number")
	ErrPermissionDenied       = errors.New("permission denied")
)

// User represents a user in the system
type User struct {
	// Identity
	ID uuid.UUID

	// Credentials
	Email         Email
	PasswordHash  PasswordHash
	EmailVerified bool
	EmailVerificationToken *string
	EmailVerificationExpiresAt *time.Time

	// Profile
	FirstName string
	LastName  string
	Phone     *PhoneNumber

	// Security
	Role              Role
	TwoFactorEnabled  bool
	TwoFactorSecret   *string

	// Preferences
	Language          string // ISO 639-1 (en, ru, etc.)
	Currency          string // ISO 4217 (USD, EUR, etc.)
	NewsletterEnabled bool

	// Status
	IsActive      bool
	IsBlocked     bool
	BlockedReason *string
	BlockedAt     *time.Time

	// Password Reset
	PasswordResetToken *string
	PasswordResetExpiresAt *time.Time

	// Metadata
	LastLoginAt *time.Time
	LastLoginIP *string

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ============================================================================
// Value Objects
// ============================================================================

// Email represents a validated email address
type Email struct {
	Value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// NewEmail creates a new Email
func NewEmail(value string) (Email, error) {
	if !emailRegex.MatchString(value) {
		return Email{}, ErrInvalidEmail
	}
	return Email{Value: value}, nil
}

// String returns string representation
func (e Email) String() string {
	return e.Value
}

// PasswordHash represents a hashed password
type PasswordHash struct {
	Hash string
}

// NewPasswordHash creates a new password hash from plain text
func NewPasswordHash(plainPassword string) (PasswordHash, error) {
	if len(plainPassword) < 8 {
		return PasswordHash{}, ErrPasswordTooShort
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return PasswordHash{}, fmt.Errorf("failed to hash password: %w", err)
	}

	return PasswordHash{Hash: string(hash)}, nil
}

// Verify verifies if the plain password matches the hash
func (p PasswordHash) Verify(plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.Hash), []byte(plainPassword))
	return err == nil
}

// PhoneNumber represents a phone number
type PhoneNumber struct {
	CountryCode string // e.g., "+1", "+7", "+886"
	Number      string // e.g., "5551234567"
}

// NewPhoneNumber creates a new PhoneNumber
func NewPhoneNumber(countryCode, number string) (PhoneNumber, error) {
	if countryCode == "" || number == "" {
		return PhoneNumber{}, ErrInvalidPhoneNumber
	}
	// Add more validation if needed
	return PhoneNumber{
		CountryCode: countryCode,
		Number:      number,
	}, nil
}

// String returns formatted phone number
func (p PhoneNumber) String() string {
	return p.CountryCode + p.Number
}

// Role represents user role
type Role string

const (
	RoleCustomer    Role = "customer"
	RoleManager     Role = "manager"
	RoleAdmin       Role = "admin"
	RoleSuperAdmin  Role = "superadmin"
)

// IsValid checks if role is valid
func (r Role) IsValid() bool {
	switch r {
	case RoleCustomer, RoleManager, RoleAdmin, RoleSuperAdmin:
		return true
	default:
		return false
	}
}

// Permission represents a permission
type Permission string

const (
	// Catalog permissions
	PermissionViewCatalog    Permission = "catalog:view"
	PermissionManageProducts Permission = "catalog:manage"

	// Order permissions
	PermissionCreateOrder   Permission = "order:create"
	PermissionViewOwnOrders Permission = "order:view:own"
	PermissionViewAllOrders Permission = "order:view:all"
	PermissionProcessOrders Permission = "order:process"

	// User permissions
	PermissionManageUsers Permission = "user:manage"

	// Analytics permissions
	PermissionViewAnalytics Permission = "analytics:view"
)

// ============================================================================
// Business Logic Methods
// ============================================================================

// NewUser creates a new User
func NewUser(email Email, password string, firstName, lastName string) (*User, error) {
	passwordHash, err := NewPasswordHash(password)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		ID:                uuid.New(),
		Email:             email,
		PasswordHash:      passwordHash,
		EmailVerified:     false,
		FirstName:         firstName,
		LastName:          lastName,
		Role:              RoleCustomer,
		Language:          "en",
		Currency:          "USD",
		NewsletterEnabled: true,
		IsActive:          true,
		IsBlocked:         false,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

// FullName returns user's full name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// CanLogin checks if user can login
func (u *User) CanLogin() error {
	if !u.IsActive {
		return ErrUserNotActive
	}
	if u.IsBlocked {
		return ErrUserBlocked
	}
	return nil
}

// VerifyPassword verifies if password is correct
func (u *User) VerifyPassword(password string) error {
	if !u.PasswordHash.Verify(password) {
		return ErrPasswordMismatch
	}
	return nil
}

// ChangePassword changes user password
func (u *User) ChangePassword(oldPassword, newPassword string) error {
	// Verify old password
	if err := u.VerifyPassword(oldPassword); err != nil {
		return err
	}

	// Create new password hash
	newHash, err := NewPasswordHash(newPassword)
	if err != nil {
		return err
	}

	u.PasswordHash = newHash
	u.UpdatedAt = time.Now()

	// Clear password reset token if exists
	u.PasswordResetToken = nil
	u.PasswordResetExpiresAt = nil

	return nil
}

// ResetPassword resets password using token
func (u *User) ResetPassword(token, newPassword string) error {
	// Verify token
	if u.PasswordResetToken == nil || *u.PasswordResetToken != token {
		return errors.New("invalid reset token")
	}

	// Check expiration
	if u.PasswordResetExpiresAt != nil && time.Now().After(*u.PasswordResetExpiresAt) {
		return errors.New("reset token expired")
	}

	// Create new password hash
	newHash, err := NewPasswordHash(newPassword)
	if err != nil {
		return err
	}

	u.PasswordHash = newHash
	u.PasswordResetToken = nil
	u.PasswordResetExpiresAt = nil
	u.UpdatedAt = time.Now()

	return nil
}

// GeneratePasswordResetToken generates a password reset token
func (u *User) GeneratePasswordResetToken() (string, error) {
	token := uuid.New().String()
	expiresAt := time.Now().Add(1 * time.Hour) // Token valid for 1 hour

	u.PasswordResetToken = &token
	u.PasswordResetExpiresAt = &expiresAt
	u.UpdatedAt = time.Now()

	return token, nil
}

// VerifyEmail marks email as verified
func (u *User) VerifyEmail() {
	u.EmailVerified = true
	u.EmailVerificationToken = nil
	u.EmailVerificationExpiresAt = nil
	u.UpdatedAt = time.Now()
}

// GenerateEmailVerificationToken generates an email verification token
func (u *User) GenerateEmailVerificationToken() (string, error) {
	token := uuid.New().String()
	expiresAt := time.Now().Add(24 * time.Hour) // Token valid for 24 hours

	u.EmailVerificationToken = &token
	u.EmailVerificationExpiresAt = &expiresAt
	u.UpdatedAt = time.Now()

	return token, nil
}

// VerifyEmailToken verifies email token
func (u *User) VerifyEmailToken(token string) error {
	if u.EmailVerificationToken == nil || *u.EmailVerificationToken != token {
		return errors.New("invalid verification token")
	}

	if u.EmailVerificationExpiresAt != nil && time.Now().After(*u.EmailVerificationExpiresAt) {
		return errors.New("verification token expired")
	}

	u.VerifyEmail()
	return nil
}

// UpdateProfile updates user profile
func (u *User) UpdateProfile(firstName, lastName string, phone *PhoneNumber) {
	u.FirstName = firstName
	u.LastName = lastName
	u.Phone = phone
	u.UpdatedAt = time.Now()
}

// UpdatePreferences updates user preferences
func (u *User) UpdatePreferences(language, currency string, newsletterEnabled bool) {
	u.Language = language
	u.Currency = currency
	u.NewsletterEnabled = newsletterEnabled
	u.UpdatedAt = time.Now()
}

// RecordLogin records a successful login
func (u *User) RecordLogin(ipAddress string) {
	now := time.Now()
	u.LastLoginAt = &now
	u.LastLoginIP = &ipAddress
	u.UpdatedAt = now
}

// Block blocks the user
func (u *User) Block(reason string) {
	now := time.Now()
	u.IsBlocked = true
	u.BlockedReason = &reason
	u.BlockedAt = &now
	u.UpdatedAt = now
}

// Unblock unblocks the user
func (u *User) Unblock() {
	u.IsBlocked = false
	u.BlockedReason = nil
	u.BlockedAt = nil
	u.UpdatedAt = time.Now()
}

// Deactivate deactivates the user
func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now()
}

// Activate activates the user
func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now()
}

// ChangeRole changes user role
func (u *User) ChangeRole(newRole Role) error {
	if !newRole.IsValid() {
		return errors.New("invalid role")
	}
	u.Role = newRole
	u.UpdatedAt = time.Now()
	return nil
}

// HasRole checks if user has a specific role
func (u *User) HasRole(role Role) bool {
	return u.Role == role
}

// HasPermission checks if user has a specific permission
func (u *User) HasPermission(permission Permission) bool {
	// Role hierarchy and permissions
	rolePermissions := map[Role][]Permission{
		RoleCustomer: {
			PermissionViewCatalog,
			PermissionCreateOrder,
			PermissionViewOwnOrders,
		},
		RoleManager: {
			PermissionViewCatalog,
			PermissionManageProducts,
			PermissionCreateOrder,
			PermissionViewOwnOrders,
			PermissionViewAllOrders,
			PermissionProcessOrders,
		},
		RoleAdmin: {
			// Admin has all permissions
			PermissionViewCatalog,
			PermissionManageProducts,
			PermissionCreateOrder,
			PermissionViewOwnOrders,
			PermissionViewAllOrders,
			PermissionProcessOrders,
			PermissionManageUsers,
			PermissionViewAnalytics,
		},
		RoleSuperAdmin: {
			// SuperAdmin has all permissions
			PermissionViewCatalog,
			PermissionManageProducts,
			PermissionCreateOrder,
			PermissionViewOwnOrders,
			PermissionViewAllOrders,
			PermissionProcessOrders,
			PermissionManageUsers,
			PermissionViewAnalytics,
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

// Enable2FA enables two-factor authentication
func (u *User) Enable2FA(secret string) {
	u.TwoFactorEnabled = true
	u.TwoFactorSecret = &secret
	u.UpdatedAt = time.Now()
}

// Disable2FA disables two-factor authentication
func (u *User) Disable2FA() {
	u.TwoFactorEnabled = false
	u.TwoFactorSecret = nil
	u.UpdatedAt = time.Now()
}

// ============================================================================
// Repository Interface
// ============================================================================

// Repository defines methods for user persistence
type Repository interface {
	// Create creates a new user
	Create(user *User) error

	// FindByID finds a user by ID
	FindByID(id uuid.UUID) (*User, error)

	// FindByEmail finds a user by email
	FindByEmail(email Email) (*User, error)

	// Update updates a user
	Update(user *User) error

	// Delete deletes a user
	Delete(id uuid.UUID) error

	// List lists users with filters
	List(filter UserFilter) ([]*User, int, error)

	// ExistsByEmail checks if email exists
	ExistsByEmail(email Email) (bool, error)
}

// UserFilter represents filter criteria for listing users
type UserFilter struct {
	Role      *Role
	IsActive  *bool
	IsBlocked *bool
	Search    string // Search by name or email

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "created_at", "email", "last_login"
	SortOrder string // "asc", "desc"
}

// ============================================================================
// Address Entity (belongs to User aggregate)
// ============================================================================

// Address represents a user address
type Address struct {
	ID       uuid.UUID
	UserID   uuid.UUID

	FirstName string
	LastName  string
	Company   *string

	AddressLine1 string
	AddressLine2 *string
	City         string
	State        string
	PostalCode   string
	Country      string // ISO 3166-1 alpha-2

	Phone *PhoneNumber

	IsDefaultShipping bool
	IsDefaultBilling  bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewAddress creates a new Address
func NewAddress(
	userID uuid.UUID,
	firstName, lastName string,
	addressLine1, city, state, postalCode, country string,
) *Address {
	now := time.Now()
	return &Address{
		ID:           uuid.New(),
		UserID:       userID,
		FirstName:    firstName,
		LastName:     lastName,
		AddressLine1: addressLine1,
		City:         city,
		State:        state,
		PostalCode:   postalCode,
		Country:      country,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// FullName returns address full name
func (a *Address) FullName() string {
	return a.FirstName + " " + a.LastName
}

// SetAsDefaultShipping sets as default shipping address
func (a *Address) SetAsDefaultShipping() {
	a.IsDefaultShipping = true
	a.UpdatedAt = time.Now()
}

// SetAsDefaultBilling sets as default billing address
func (a *Address) SetAsDefaultBilling() {
	a.IsDefaultBilling = true
	a.UpdatedAt = time.Now()
}