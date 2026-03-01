package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-blog/internal/apperror"
	"github.com/yourusername/go-blog/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	List(ctx context.Context, offset, limit int) ([]*model.User, int64, error)
	SetResetToken(ctx context.Context, userID uuid.UUID, token string, expiry time.Time) error
	GetByResetToken(ctx context.Context, token string) (*model.User, error)
	ClearResetToken(ctx context.Context, userID uuid.UUID) error
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{pool: pool}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (email, username, password_hash, full_name, bio, role)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		user.Email, user.Username, user.PasswordHash, user.FullName, user.Bio, user.Role,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, full_name, bio, role, is_active,
	          reset_token, reset_token_expiry, created_at, updated_at
	          FROM users WHERE id = $1`

	user := &model.User{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.Username, &user.PasswordHash,
		&user.FullName, &user.Bio, &user.Role, &user.IsActive,
		&user.ResetToken, &user.ResetTokenExpiry,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("user not found")
	}
	return user, err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, full_name, bio, role, is_active,
	          reset_token, reset_token_expiry, created_at, updated_at
	          FROM users WHERE email = $1`

	user := &model.User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.Username, &user.PasswordHash,
		&user.FullName, &user.Bio, &user.Role, &user.IsActive,
		&user.ResetToken, &user.ResetTokenExpiry,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("user not found")
	}
	return user, err
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, full_name, bio, role, is_active,
	          reset_token, reset_token_expiry, created_at, updated_at
	          FROM users WHERE username = $1`

	user := &model.User{}
	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Email, &user.Username, &user.PasswordHash,
		&user.FullName, &user.Bio, &user.Role, &user.IsActive,
		&user.ResetToken, &user.ResetTokenExpiry,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewNotFound("user not found")
	}
	return user, err
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET full_name = $1, bio = $2, role = $3, is_active = $4,
	          password_hash = $5, updated_at = NOW()
	          WHERE id = $6 RETURNING updated_at`

	return r.pool.QueryRow(ctx, query,
		user.FullName, user.Bio, user.Role, user.IsActive, user.PasswordHash, user.ID,
	).Scan(&user.UpdatedAt)
}

func (r *userRepository) List(ctx context.Context, offset, limit int) ([]*model.User, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, email, username, password_hash, full_name, bio, role, is_active,
	          reset_token, reset_token_expiry, created_at, updated_at
	          FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}
		if err := rows.Scan(
			&user.ID, &user.Email, &user.Username, &user.PasswordHash,
			&user.FullName, &user.Bio, &user.Role, &user.IsActive,
			&user.ResetToken, &user.ResetTokenExpiry,
			&user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, nil
}

func (r *userRepository) SetResetToken(ctx context.Context, userID uuid.UUID, token string, expiry time.Time) error {
	query := `UPDATE users SET reset_token = $1, reset_token_expiry = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, token, expiry, userID)
	return err
}

func (r *userRepository) GetByResetToken(ctx context.Context, token string) (*model.User, error) {
	query := `SELECT id, email, username, password_hash, full_name, bio, role, is_active,
	          reset_token, reset_token_expiry, created_at, updated_at
	          FROM users WHERE reset_token = $1 AND reset_token_expiry > NOW()`

	user := &model.User{}
	err := r.pool.QueryRow(ctx, query, token).Scan(
		&user.ID, &user.Email, &user.Username, &user.PasswordHash,
		&user.FullName, &user.Bio, &user.Role, &user.IsActive,
		&user.ResetToken, &user.ResetTokenExpiry,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.NewBadRequest("invalid or expired reset token")
	}
	return user, err
}

func (r *userRepository) ClearResetToken(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET reset_token = NULL, reset_token_expiry = NULL, updated_at = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, userID)
	return err
}
