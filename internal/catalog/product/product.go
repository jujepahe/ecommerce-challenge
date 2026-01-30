package product

import (
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/category"
	"github.com/shopspring/decimal"
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	code     string
	price    decimal.Decimal
	variants []Variant
	category *category.Category
}

// New creates a new Prodcut
func New(code string, price decimal.Decimal, variants []Variant, category *category.Category) Product {
	return Product{
		code:     code,
		price:    price,
		variants: variants,
		category: category,
	}
}

// Code returns product human-readable unique code
func (p Product) Code() string {
	return p.code
}

// Code returns product price
func (p Product) Price() decimal.Decimal {
	return p.price
}

// Variants returns product variants
func (p Product) Variants() []Variant {
	return p.variants
}

// Category returns product variants
func (p Product) Category() *category.Category {
	return p.category
}
