package entity

import "time"

// Product represents the core product domain model.
type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int32     `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductInput holds validated input for product creation.
type CreateProductInput struct {
	Name        string
	Description string
	Price       float64
	Stock       int32
}

// UpdateProductInput holds validated input for product update.
type UpdateProductInput struct {
	ID          int64
	Name        string
	Description string
	Price       float64
	Stock       int32
}

// ProductListResult is a paginated list of products.
type ProductListResult struct {
	Products   []Product
	TotalCount int64
	Page       int32
	TotalPages int32
}
