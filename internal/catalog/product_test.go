package catalog_test

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/shopspring/decimal"
)

type ProductMother struct {
	product catalog.Product
}

func NewProductMother() *ProductMother {
	return &ProductMother{}
}

func (m *ProductMother) Random() *ProductMother {
	fake := faker.New()

	productID := fake.UInt()

	variants := make([]catalog.Variant, fake.Int8Between(0, 5))
	for i := range variants {
		variants[i] = NewVariantMother().Random().WithProductID(productID).Build()
	}

	m.product = catalog.New(productID, fake.UUID().V4(), decimal.New(fake.Int64(), fake.Int32()), variants)

	return m
}

func (m *ProductMother) Build() catalog.Product {
	return m.product
}
