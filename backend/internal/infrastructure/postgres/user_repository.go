package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourorg/autoparts-platform/backend/internal/domain/user"
	pkgerrors "github.com/yourorg/autoparts-platform/backend/pkg/errors"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

// UserRepository implements user.Repository
type UserRepository struct {
	db  *DB
	log *logger.Logger
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *DB, log *logger.Logger) *UserRepository {
	return &UserRepository{
		db:  db,
		log: log,
	}
}

// userModel represents user table schema
type userModel struct {
	ID                         uuid.UUID      `db:"id"`
	Email                      string         `db:"email"`
	PasswordHash               string         `db:"password_hash"`
	FirstName                  string         `db:"first_name"`
	LastName                   string         `db:"last_name"`
	Phone                      *string        `db:"phone"`
	Role                       string         `db:"role"`
	EmailVerified              bool           `db:"email_verified"`
	EmailVerificationToken     *string        `db:"email_verification_token"`
	EmailVerificationExpiresAt *sql.NullTime  `db:"email_verification_expires_at"`
	TwoFactorEnabled           bool           `db:"two_factor_enabled"`
	TwoFactorSecret            *string        `db:"two_factor_secret"`
	Language                   string         `db:"language"`
	Currency                   string         `db:"currency"`
	NewsletterEnabled          bool           `db:"newsletter_enabled"`
	IsActive                   bool           `db:"is_active"`
	IsBlocked                  bool           `db:"is_blocked"`
	BlockedReason              *string        `db:"blocked_reason"`
	BlockedAt                  *sql.NullTime  `db:"blocked_at"`
	PasswordResetToken         *string        `db:"password_reset_token"`
	PasswordResetExpiresAt     *sql.NullTime  `db:"password_reset_expires_at"`
	LastLoginAt                *sql.NullTime  `db:"last_login_at"`
	LastLoginIP                *string        `db:"last_login_ip"`
	CreatedAt                  sql.NullTime   `db:"created_at"`
	UpdatedAt                  sql.NullTime   `db:"updated_at"`
}

// ============================================================================
// Mapping Functions
// ============================================================================

// toModel converts domain User to database model
func (r *UserRepository) toModel(u *user.User) *userModel {
	var phone *string
	if u.Phone != nil {
		phoneStr := u.Phone.String()
		phone = &phoneStr
	}

	var emailVerificationExpiresAt *sql.NullTime
	if u.EmailVerificationExpiresAt != nil {
		emailVerificationExpiresAt = &sql.NullTime{
			Time:  *u.EmailVerificationExpiresAt,
			Valid: true,
		}
	}

	var blockedAt *sql.NullTime
	if u.BlockedAt != nil {
		blockedAt = &sql.NullTime{Time: *u.BlockedAt, Valid: true}
	}

	var passwordResetExpiresAt *sql.NullTime
	if u.PasswordResetExpiresAt != nil {
		passwordResetExpiresAt = &sql.NullTime{
			Time:  *u.PasswordResetExpiresAt,
			Valid: true,
		}
	}

	var lastLoginAt *sql.NullTime
	if u.LastLoginAt != nil {
		lastLoginAt = &sql.NullTime{Time: *u.LastLoginAt, Valid: true}
	}

	return &userModel{
		ID:                         u.ID,
		Email:                      u.Email.String(),
		PasswordHash:               u.PasswordHash.Hash,
		FirstName:                  u.FirstName,
		LastName:                   u.LastName,
		Phone:                      phone,
		Role:                       string(u.Role),
		EmailVerified:              u.EmailVerified,
		EmailVerificationToken:     u.EmailVerificationToken,
		EmailVerificationExpiresAt: emailVerificationExpiresAt,
		TwoFactorEnabled:           u.TwoFactorEnabled,
		TwoFactorSecret:            u.TwoFactorSecret,
		Language:                   u.Language,
		Currency:                   u.Currency,
		NewsletterEnabled:          u.NewsletterEnabled,
		IsActive:                   u.IsActive,
		IsBlocked:                  u.IsBlocked,
		BlockedReason:              u.BlockedReason,
		BlockedAt:                  blockedAt,
		PasswordResetToken:         u.PasswordResetToken,
		PasswordResetExpiresAt:     passwordResetExpiresAt,
		LastLoginAt:                lastLoginAt,
		LastLoginIP:                u.LastLoginIP,
		CreatedAt:                  sql.NullTime{Time: u.CreatedAt, Valid: true},
		UpdatedAt:                  sql.NullTime{Time: u.UpdatedAt, Valid: true},
	}
}

// toDomain converts database model to domain User
func (r *UserRepository) toDomain(m *userModel) (*user.User, error) {
	email, err := user.NewEmail(m.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	var phone *user.PhoneNumber
	if m.Phone != nil && *m.Phone != "" {
		// Parse phone (simplified)
		p, err := user.NewPhoneNumber("+1", *m.Phone)
		if err == nil {
			phone = &p
		}
	}

	u := &user.User{
		ID:           m.ID,
		Email:        email,
		PasswordHash: user.PasswordHash{Hash: m.PasswordHash},
		FirstName:    m.FirstName,
		LastName:     m.LastName,
		Phone:        phone,
		Role:         user.Role(m.Role),
		EmailVerified: m.EmailVerified,
		EmailVerificationToken: m.EmailVerificationToken,
		TwoFactorEnabled: m.TwoFactorEnabled,
		TwoFactorSecret:  m.TwoFactorSecret,
		Language:         m.Language,
		Currency:         m.Currency,
		NewsletterEnabled: m.NewsletterEnabled,
		IsActive:         m.IsActive,
		IsBlocked:        m.IsBlocked,
		BlockedReason:    m.BlockedReason,
		PasswordResetToken: m.PasswordResetToken,
		LastLoginIP:      m.LastLoginIP,
		CreatedAt:        m.CreatedAt.Time,
		UpdatedAt:        m.UpdatedAt.Time,
	}

	if m.EmailVerificationExpiresAt != nil && m.EmailVerificationExpiresAt.Valid {
		u.EmailVerificationExpiresAt = &m.EmailVerificationExpiresAt.Time
	}

	if m.BlockedAt != nil && m.BlockedAt.Valid {
		u.BlockedAt = &m.BlockedAt.Time
	}

	if m.PasswordResetExpiresAt != nil && m.PasswordResetExpiresAt.Valid {
		u.PasswordResetExpiresAt = &m.PasswordResetExpiresAt.Time
	}

	if m.LastLoginAt != nil && m.LastLoginAt.Valid {
		u.LastLoginAt = &m.LastLoginAt.Time
	}

	return u, nil
}

// ============================================================================
// Repository Implementation
// ============================================================================

// Create creates a new user
func (r *UserRepository) Create(u *user.User) error {
	ctx := context.Background()

	model := r.toModel(u)

	query := `
		INSERT INTO users (
			id, email, password_hash, first_name, last_name, phone,
			role, email_verified, email_verification_token, email_verification_expires_at,
			two_factor_enabled, two_factor_secret,
			language, currency, newsletter_enabled,
			is_active, is_blocked, blocked_reason, blocked_at,
			password_reset_token, password_reset_expires_at,
			last_login_at, last_login_ip,
			created_at, updated_at
		) VALUES (
			:id, :email, :password_hash, :first_name, :last_name, :phone,
			:role, :email_verified, :email_verification_token, :email_verification_expires_at,
			:two_factor_enabled, :two_factor_secret,
			:language, :currency, :newsletter_enabled,
			:is_active, :is_blocked, :blocked_reason, :blocked_at,
			:password_reset_token, :password_reset_expires_at,
			:last_login_at, :last_login_ip,
			:created_at, :updated_at
		)
	`

	_, err := r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		r.log.WithError(err).Error("Failed to create user")
		return pkgerrors.Database("create user", err)
	}

	r.log.WithField("user_id", u.ID).Info("User created")
	return nil
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id uuid.UUID) (*user.User, error) {
	ctx := context.Background()

	var model userModel
	query := `SELECT * FROM users WHERE id = $1`

	err := r.db.GetContext(ctx, &model, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgerrors.NotFoundWithID("User", id.String())
		}
		r.log.WithError(err).Error("Failed to find user by ID")
		return nil, pkgerrors.Database("find user", err)
	}

	return r.toDomain(&model)
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email user.Email) (*user.User, error) {
	ctx := context.Background()

	var model userModel
	query := `SELECT * FROM users WHERE email = $1`

	err := r.db.GetContext(ctx, &model, query, email.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgerrors.NotFound("User")
		}
		r.log.WithError(err).Error("Failed to find user by email")
		return nil, pkgerrors.Database("find user", err)
	}

	return r.toDomain(&model)
}

// Update updates a user
func (r *UserRepository) Update(u *user.User) error {
	ctx := context.Background()

	model := r.toModel(u)

	query := `
		UPDATE users SET
			email = :email,
			password_hash = :password_hash,
			first_name = :first_name,
			last_name = :last_name,
			phone = :phone,
			role = :role,
			email_verified = :email_verified,
			email_verification_token = :email_verification_token,
			email_verification_expires_at = :email_verification_expires_at,
			two_factor_enabled = :two_factor_enabled,
			two_factor_secret = :two_factor_secret,
			language = :language,
			currency = :currency,
			newsletter_enabled = :newsletter_enabled,
			is_active = :is_active,
			is_blocked = :is_blocked,
			blocked_reason = :blocked_reason,
			blocked_at = :blocked_at,
			password_reset_token = :password_reset_token,
			password_reset_expires_at = :password_reset_expires_at,
			last_login_at = :last_login_at,
			last_login_ip = :last_login_ip,
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		r.log.WithError(err).Error("Failed to update user")
		return pkgerrors.Database("update user", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return pkgerrors.NotFoundWithID("User", u.ID.String())
	}

	r.log.WithField("user_id", u.ID).Info("User updated")
	return nil
}

// Delete deletes a user
func (r *UserRepository) Delete(id uuid.UUID) error {
	ctx := context.Background()

	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.log.WithError(err).Error("Failed to delete user")
		return pkgerrors.Database("delete user", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return pkgerrors.NotFoundWithID("User", id.String())
	}

	r.log.WithField("user_id", id).Info("User deleted")
	return nil
}

// List lists users with filters
func (r *UserRepository) List(filter user.UserFilter) ([]*user.User, int, error) {
	ctx := context.Background()

	// Build WHERE clause
	var whereClauses []string
	var args []interface{}
	argIndex := 1

	if filter.Role != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("role = $%d", argIndex))
		args = append(args, string(*filter.Role))
		argIndex++
	}

	if filter.IsActive != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	if filter.IsBlocked != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("is_blocked = $%d", argIndex))
		args = append(args, *filter.IsBlocked)
		argIndex++
	}

	if filter.Search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf(
			"(first_name ILIKE $%d OR last_name ILIKE $%d OR email ILIKE $%d)",
			argIndex, argIndex, argIndex,
		))
		args = append(args, "%"+filter.Search+"%")
		argIndex++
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
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereClause)
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		r.log.WithError(err).Error("Failed to count users")
		return nil, 0, pkgerrors.Database("count users", err)
	}

	// Build ORDER BY
	allowedSortFields := map[string]string{
		"created_at": "created_at",
		"email":      "email",
		"last_login": "last_login_at",
		"default":    "created_at",
	}
	orderBy := BuildOrderBy(filter.SortBy, filter.SortOrder, allowedSortFields)

	// Build pagination
	pagination := BuildPagination(filter.Limit, filter.Offset)

	// Query users
	query := fmt.Sprintf(
		"SELECT * FROM users %s %s %s",
		whereClause,
		orderBy,
		pagination,
	)

	var models []userModel
	if err := r.db.SelectContext(ctx, &models, query, args...); err != nil {
		r.log.WithError(err).Error("Failed to list users")
		return nil, 0, pkgerrors.Database("list users", err)
	}

	// Convert to domain
	users := make([]*user.User, 0, len(models))
	for _, model := range models {
		u, err := r.toDomain(&model)
		if err != nil {
			r.log.WithError(err).Error("Failed to convert user to domain")
			continue
		}
		users = append(users, u)
	}

	return users, total, nil
}

// ExistsByEmail checks if email exists
func (r *UserRepository) ExistsByEmail(email user.Email) (bool, error) {
	ctx := context.Background()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	err := r.db.GetContext(ctx, &exists, query, email.String())
	if err != nil {
		r.log.WithError(err).Error("Failed to check if email exists")
		return false, pkgerrors.Database("check email exists", err)
	}

	return exists, nil
}