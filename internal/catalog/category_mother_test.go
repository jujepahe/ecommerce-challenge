package catalog_test

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

type CategoryMother struct {
	category catalog.Category
}

func NewCategoryMother() *CategoryMother {
	return &CategoryMother{}
}

func (m *CategoryMother) Random() *CategoryMother {
	fake := faker.New()

	variants := make([]catalog.Variant, fake.Int8Between(0, 5))
	for i := range variants {
		variants[i] = NewVariantMother().Random().Build()
	}

	m.category = catalog.NewCategory(fake.UUID().V4(), fake.Car().FuelType())

	return m
}

func (m *CategoryMother) Build() catalog.Category {
	return m.category
}
