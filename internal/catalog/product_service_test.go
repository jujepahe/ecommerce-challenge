package catalog_test

import (
	"slices"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_ListProducts(t *testing.T) {
	testCases := []struct {
		name        string
		storedProds []catalog.Product
	}{
		{
			name: "All products stored in repository are listed",
			storedProds: []catalog.Product{
				NewProductMother().Random().Build(),
			},
		},
		{
			name:        "There are no products stored in the repository",
			storedProds: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			prodRepo := storage.NewMemoryProductsRepo(tc.storedProds...)
			svc := catalog.NewProductService(prodRepo)
			res, err := svc.ListProducts(t.Context(), nil)
			require.NoError(t, err)

			assert.Len(t, res.Products, len(tc.storedProds))
			for _, sp := range tc.storedProds {
				exists := slices.ContainsFunc(res.Products, func(p catalog.ListedProduct) bool {
					return p.Code == sp.Code() && p.Price == sp.Price()
				})

				assert.True(t, exists, "Missing expected product in response")
			}
		})
	}
}
