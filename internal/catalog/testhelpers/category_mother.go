package testhelpers

import (
	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/category"
)

type CategoryMother struct {
	category category.Category
}

func NewCategoryMother() *CategoryMother {
	return &CategoryMother{}
}

func (m *CategoryMother) Random() *CategoryMother {
	fake := faker.New()

	m.category = category.New(fake.UUID().V4(), fake.Car().FuelType())

	return m
}

func (m *CategoryMother) Build() category.Category {
	return m.category
}
