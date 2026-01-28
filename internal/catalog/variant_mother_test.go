package catalog_test

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/shopspring/decimal"
)

type VariantMother struct {
	variant catalog.Variant
}

func NewVariantMother() *VariantMother {
	return &VariantMother{}
}

func (m *VariantMother) Random() *VariantMother {
	fake := faker.New()
	m.variant = catalog.NewVariant(fake.Car().Maker(), fake.Car().Model(), decimal.New(fake.Int64(), fake.Int32()))
	return m
}

func (m *VariantMother) Build() catalog.Variant {
	return m.variant
}
