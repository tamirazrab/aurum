package persistent

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/pkg/postgres"
	"github.com/ducnpdev/godev-kit/services/product/internal/entity"
	"github.com/jackc/pgx/v5"
)

// ProductPostgresRepo implements repo.ProductRepo using PostgreSQL.
type ProductPostgresRepo struct {
	*postgres.Postgres
}

func NewProductPostgresRepo(pg *postgres.Postgres) *ProductPostgresRepo {
	return &ProductPostgresRepo{pg}
}

func (r *ProductPostgresRepo) Create(ctx context.Context, product entity.Product) (*entity.Product, error) {
	sql, args, err := r.Builder.
		Insert("products").
		Columns("name", "description", "price", "stock").
		Values(product.Name, product.Description, product.Price, product.Stock).
		Suffix("RETURNING id, name, description, price, stock, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("ProductPostgresRepo - Create - Builder: %w", err)
	}

	var result entity.Product
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&result.ID, &result.Name, &result.Description,
		&result.Price, &result.Stock, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("ProductPostgresRepo - Create - QueryRow: %w", err)
	}
	return &result, nil
}

func (r *ProductPostgresRepo) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
	sql, args, err := r.Builder.
		Select("id", "name", "description", "price", "stock", "created_at", "updated_at").
		From("products").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("ProductPostgresRepo - GetByID - Builder: %w", err)
	}

	var product entity.Product
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&product.ID, &product.Name, &product.Description,
		&product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errutil.Wrap(errutil.ErrNotFound, "product %d", id)
		}
		return nil, fmt.Errorf("ProductPostgresRepo - GetByID - QueryRow: %w", err)
	}
	return &product, nil
}

func (r *ProductPostgresRepo) List(ctx context.Context, offset, limit int) ([]entity.Product, int64, error) {
	countSQL, countArgs, err := r.Builder.Select("COUNT(*)").From("products").ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("ProductPostgresRepo - List - count Builder: %w", err)
	}

	var totalCount int64
	if err := r.Pool.QueryRow(ctx, countSQL, countArgs...).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("ProductPostgresRepo - List - count QueryRow: %w", err)
	}

	sql, args, err := r.Builder.
		Select("id", "name", "description", "price", "stock", "created_at", "updated_at").
		From("products").
		OrderBy("id ASC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("ProductPostgresRepo - List - Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ProductPostgresRepo - List - Query: %w", err)
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var p entity.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("ProductPostgresRepo - List - Scan: %w", err)
		}
		products = append(products, p)
	}
	return products, totalCount, nil
}

func (r *ProductPostgresRepo) Update(ctx context.Context, product entity.Product) (*entity.Product, error) {
	sql, args, err := r.Builder.
		Update("products").
		Set("name", product.Name).
		Set("description", product.Description).
		Set("price", product.Price).
		Set("stock", product.Stock).
		Set("updated_at", squirrel.Expr("NOW()")).
		Where(squirrel.Eq{"id": product.ID}).
		Suffix("RETURNING id, name, description, price, stock, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("ProductPostgresRepo - Update - Builder: %w", err)
	}

	var result entity.Product
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&result.ID, &result.Name, &result.Description,
		&result.Price, &result.Stock, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("ProductPostgresRepo - Update - QueryRow: %w", err)
	}
	return &result, nil
}

func (r *ProductPostgresRepo) Delete(ctx context.Context, id int64) error {
	sql, args, err := r.Builder.Delete("products").Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("ProductPostgresRepo - Delete - Builder: %w", err)
	}

	result, err := r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("ProductPostgresRepo - Delete - Exec: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errutil.Wrap(errutil.ErrNotFound, "product %d", id)
	}
	return nil
}

func (r *ProductPostgresRepo) DecrementStock(ctx context.Context, productID int64, quantity int32) error {
	sql, args, err := r.Builder.
		Update("products").
		Set("stock", squirrel.Expr("stock - ?", quantity)).
		Where(squirrel.Eq{"id": productID}).
		Where("stock >= ?", quantity).
		ToSql()
	if err != nil {
		return fmt.Errorf("ProductPostgresRepo - DecrementStock - Builder: %w", err)
	}

	result, err := r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("ProductPostgresRepo - DecrementStock - Exec: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errutil.ErrInsufficientStock
	}
	return nil
}
