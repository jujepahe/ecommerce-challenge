package catalog

import (
	"github.com/shopspring/decimal"
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	code     string
	price    decimal.Decimal
	variants []Variant
	category *Category
}

// NewProduct creates a new Prodcut
func NewProduct(code string, price decimal.Decimal, variants []Variant, category *Category) Product {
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
func (p Product) Category() *Category {
	return p.category
}
