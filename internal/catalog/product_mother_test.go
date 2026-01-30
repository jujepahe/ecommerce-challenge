package catalog_test

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/shopspring/decimal"
)

type ProductMother struct {
	code     string
	variants []catalog.Variant
	price    decimal.Decimal
	category *catalog.Category
}

func NewProductMother() *ProductMother {
	return &ProductMother{}
}

func (m *ProductMother) Random() *ProductMother {
	fake := faker.New()

	variants := make([]catalog.Variant, fake.Int8Between(0, 5))
	for i := range variants {
		variants[i] = NewVariantMother().Random().Build()
	}

	m.code = fake.Car().Plate()
	m.price = decimal.New(fake.Int64Between(0, 2000), 1)
	m.variants = variants
	m.category = Pointer(NewCategoryMother().Build())

	return m
}

func (m *ProductMother) WithCode(code string) *ProductMother {
	m.code = code
	return m
}

func (m *ProductMother) WithVariants(variants []catalog.Variant) *ProductMother {
	m.variants = variants
	return m
}

func (m *ProductMother) Build() catalog.Product {
	return catalog.NewProduct(m.code, m.price, m.variants, m.category)
}
