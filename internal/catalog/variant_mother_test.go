package catalog_test

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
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
	m.price = Pointer(decimal.New(fake.Int64Between(0, 20), -2))
	return m
}

func (m *VariantMother) WithPrice(price *decimal.Decimal) *VariantMother {
	m.price = price
	return m
}

func (m *VariantMother) Build() catalog.Variant {
	return catalog.NewVariant(m.name, m.sku, m.price)
}
