package catalog

import "github.com/shopspring/decimal"

// Variant represents a product variant in the catalog.
// It includes a unique name, SKU, and an optional price.
// Variants can be used to represent different configurations or options for a product.
type Variant struct {
	ID        uint
	ProductID uint
	Name      string
	SKU       string
	Price     decimal.Decimal
}

// NewVariant initialized a product variant
func NewVariant(id, productID uint, name, sku string, price decimal.Decimal) Variant {
	return Variant{
		ID:        id,
		ProductID: productID,
		Name:      name,
		SKU:       sku,
		Price:     price,
	}
}
