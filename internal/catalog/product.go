package catalog

import (
	"context"

	"github.com/shopspring/decimal"
)

// Product represents an item in the catalog.
type Product struct {
	ID       uint
	Code     string
	Price    decimal.Decimal
	Variants []Variant
}

func New(id uint, code string, price decimal.Decimal, variants []Variant) Product {
	return Product{
		ID:       id,
		Code:     code,
		Price:    price,
		Variants: variants,
	}
}

// Repository defines the contract for implementing a product repository
type Repository interface {
	GetAllProducts(ctx context.Context) ([]Product, error)
}
