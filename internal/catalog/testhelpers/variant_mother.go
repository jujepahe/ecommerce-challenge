package testhelpers

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
	"github.com/mytheresa/go-hiring-challenge/pkg/pointer"
	"github.com/shopspring/decimal"
)

type VariantMother struct {
	name  string
	sku   string
	price *decimal.Decimal
}

func NewVariantMother() *VariantMother {
	return &VariantMother{}
}

func (m *VariantMother) Random() *VariantMother {
	fake := faker.New()
	m.name = fake.Car().Maker()
	m.sku = fake.Car().Model()
	m.price = pointer.Pointer(decimal.New(fake.Int64Between(0, 20), -2))
	return m
}

func (m *VariantMother) WithPrice(price *decimal.Decimal) *VariantMother {
	m.price = price
	return m
}

func (m *VariantMother) Build() product.Variant {
	return product.NewVariant(m.name, m.sku, m.price)
}
