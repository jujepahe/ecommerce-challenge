package product

import "github.com/shopspring/decimal"

// Variant represents a product variant in the catalog.
// It includes a unique name, SKU, and an optional price.
// Variants can be used to represent different configurations or options for a product.
type Variant struct {
	name  string
	sku   string
	price *decimal.Decimal
}

// NewVariant initializes a product variant.
func NewVariant(name, sku string, price *decimal.Decimal) Variant {
	return Variant{
		name:  name,
		sku:   sku,
		price: price,
	}
}

// Name returns variant name.
func (v *Variant) Name() string {
	return v.name
}

// SKU returns variant SKU.
func (v *Variant) SKU() string {
	return v.sku
}

// Price returns the variant price. If it does not have a price,
// returns the prodcut price.
func (v *Variant) Price(p Product) decimal.Decimal {
	if v.price == nil {
		return p.Price()
	}

	return *v.price
}
