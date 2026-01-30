package category_test

import (
	"slices"
	"testing"

	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/category"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryService(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		fake := faker.New()

		testCases := []struct {
			name   string
			params category.CreateCategoryCommand
			error  error
		}{
			{
				name: "All categorys stored in repository are listed",
				params: category.CreateCategoryCommand{
					Code: fake.Car().Plate(),
					Name: fake.Car().Model(),
				},
				error: nil,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				repo := storage.NewMemoryCategoryRepo()
				svc := category.NewService(repo)
				err := svc.CreateCategory(t.Context(), tc.params)
				require.ErrorIs(t, err, tc.error)

				categories, err := repo.List(t.Context())
				require.NoError(t, err)

				found := slices.ContainsFunc(categories, func(c category.Category) bool {
					return c.Code() == tc.params.Code && c.Name() == tc.params.Name
				})

				assert.Truef(t, found, "Category not found in repository after creation")
			})
		}
	})

	t.Run("Create_InvalidParams", func(t *testing.T) {
		fake := faker.New()

		testCases := []struct {
			name   string
			params category.CreateCategoryCommand
		}{
			{
				name: "Empty code",
				params: category.CreateCategoryCommand{
					Name: fake.Car().Model(),
				},
			},
			{
				name: "Empty name",
				params: category.CreateCategoryCommand{
					Code: fake.Car().Model(),
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				repo := storage.NewMemoryCategoryRepo()
				svc := category.NewService(repo)
				err := svc.CreateCategory(t.Context(), tc.params)
				require.ErrorAs(t, err, &catalog.ValidationError{})
			})
		}
	})
}
