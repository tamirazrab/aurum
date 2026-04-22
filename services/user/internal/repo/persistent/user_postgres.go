package persistent

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
	"github.com/jackc/pgx/v5"
)

// UserPostgresRepo implements repo.UserRepo using PostgreSQL with pgxpool and squirrel.
type UserPostgresRepo struct {
	*postgres.Postgres
}

// NewUserPostgresRepo creates a new UserPostgresRepo.
func NewUserPostgresRepo(pg *postgres.Postgres) *UserPostgresRepo {
	return &UserPostgresRepo{pg}
}

// Create inserts a new user and returns it with the generated ID and timestamps.
func (r *UserPostgresRepo) Create(ctx context.Context, user entity.User) (*entity.User, error) {
	sql, args, err := r.Builder.
		Insert("users").
		Columns("full_name", "email", "password_hash").
		Values(user.FullName, user.Email, user.PasswordHash).
		Suffix("RETURNING id, full_name, email, password_hash, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("UserPostgresRepo - Create - Builder: %w", err)
	}

	var result entity.User
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&result.ID, &result.FullName, &result.Email,
		&result.PasswordHash, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("UserPostgresRepo - Create - QueryRow: %w", err)
	}

	return &result, nil
}

// GetByID retrieves a user by their primary key.
func (r *UserPostgresRepo) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	sql, args, err := r.Builder.
		Select("id", "full_name", "email", "password_hash", "created_at", "updated_at").
		From("users").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("UserPostgresRepo - GetByID - Builder: %w", err)
	}

	var user entity.User
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.FullName, &user.Email,
		&user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "user with id %d", id)
		}
		return nil, fmt.Errorf("UserPostgresRepo - GetByID - QueryRow: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a user by their email address.
func (r *UserPostgresRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	sql, args, err := r.Builder.
		Select("id", "full_name", "email", "password_hash", "created_at", "updated_at").
		From("users").
		Where(squirrel.Eq{"email": email}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("UserPostgresRepo - GetByEmail - Builder: %w", err)
	}

	var user entity.User
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.FullName, &user.Email,
		&user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "user with email %s", email)
		}
		return nil, fmt.Errorf("UserPostgresRepo - GetByEmail - QueryRow: %w", err)
	}

	return &user, nil
}
