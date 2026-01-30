package testhelpers

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/category"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
	"github.com/mytheresa/go-hiring-challenge/pkg/pointer"
	"github.com/shopspring/decimal"
)

type ProductMother struct {
	code     string
	variants []product.Variant
	price    decimal.Decimal
	category *category.Category
}

func NewProductMother() *ProductMother {
	return &ProductMother{}
}

func (m *ProductMother) Random() *ProductMother {
	fake := faker.New()

	variants := make([]product.Variant, fake.Int8Between(0, 5))
	for i := range variants {
		variants[i] = NewVariantMother().Random().Build()
	}

	m.code = fake.Car().Plate()
	m.price = decimal.New(fake.Int64Between(0, 20), 1)
	m.variants = variants
	m.category = pointer.Pointer(NewCategoryMother().Build())

	return m
}

func (m *ProductMother) WithCode(code string) *ProductMother {
	m.code = code
	return m
}

func (m *ProductMother) WithCategory(category *category.Category) *ProductMother {
	m.category = category
	return m
}

func (m *ProductMother) WithPrice(price decimal.Decimal) *ProductMother {
	m.price = price
	return m
}

func (m *ProductMother) WithVariants(variants []product.Variant) *ProductMother {
	m.variants = variants
	return m
}

func (m *ProductMother) Build() product.Product {
	return product.New(m.code, m.price, m.variants, m.category)
}
