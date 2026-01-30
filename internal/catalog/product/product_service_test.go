package product_test

import (
	"slices"
	"testing"

	"github.com/jaswdr/faker"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/storage"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/testhelpers"
	"github.com/mytheresa/go-hiring-challenge/pkg/pointer"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_ListProducts(t *testing.T) {
	categoryToFilter := testhelpers.NewCategoryMother().Random().Build()
	t.Run("Valid query", func(t *testing.T) {
		// 15 test products
		testProducts := []product.Product{
			testhelpers.NewProductMother().Random().
				WithPrice(decimal.New(20, -2)).
				WithCategory(&categoryToFilter).Build(),
			testhelpers.NewProductMother().Random().
				WithPrice(decimal.New(20, -2)).
				WithCategory(&categoryToFilter).Build(),
			testhelpers.NewProductMother().Random().
				WithPrice(decimal.New(20, -2)).
				Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
			testhelpers.NewProductMother().Random().Build(),
		}

		testCases := []struct {
			name        string
			storedProds []product.Product
			query       *product.ListProductsQuery
			expected    []product.Product
		}{
			{
				name:        "Products are listed with default offset and limit",
				storedProds: testProducts,
				expected:    testProducts[:10],
			},
			{
				name:        "There are no products stored in the repository",
				storedProds: nil,
				expected:    nil,
			},
			{
				name:        "The number limit amout of products is returnes if possible",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Limit: pointer.Pointer(3),
				},
				expected: testProducts[0:3],
			},
			{
				name:        "Products are listed starting in offset",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Offset: pointer.Pointer(2),
					Limit:  pointer.Pointer(3),
				},
				expected: testProducts[2:5],
			},
			{
				name:        "If limit goes beyond limits, list from offset to last element",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Offset: pointer.Pointer(2),
					Limit:  pointer.Pointer(100),
				},
				expected: testProducts[2:],
			},
			{
				name:        "If offset is beyond last element, returns empty list",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Offset: pointer.Pointer(len(testProducts) + 10),
				},
				expected: nil,
			},
			{
				name:        "Should filter by category code",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Filters: []catalog.Filter{
						{Field: "category", OP: "EQ", Value: categoryToFilter.Code()},
					},
				},
				expected: testProducts[:2],
			},
			{
				name:        "Should filter products with price less than",
				storedProds: testProducts,
				query: &product.ListProductsQuery{
					Filters: []catalog.Filter{
						{Field: "price", OP: "LT", Value: 10},
					},
				},
				expected: testProducts[:3],
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				prodRepo := storage.NewMemoryProductsRepo(tc.storedProds...)
				svc := product.NewService(prodRepo)

				res, err := svc.ListProducts(t.Context(), tc.query)
				require.NoError(t, err)

				assert.Len(t, res.Products, len(tc.expected))
				for i, sp := range tc.expected {
					exists := slices.ContainsFunc(res.Products, func(p product.ListedProduct) bool {
						return p.Code == sp.Code() && p.Price == sp.Price().InexactFloat64()
					})

					assert.Truef(t, exists, "Missing expected product in index %d in response", i)
				}
			})
		}
	})

	t.Run("Invalid query", func(t *testing.T) {
		testCases := []struct {
			name  string
			query *product.ListProductsQuery
		}{
			{"Limit too big", &product.ListProductsQuery{Limit: pointer.Pointer(200)}},
			{"Limit 0", &product.ListProductsQuery{Limit: pointer.Pointer(0)}},
			{"Negative limit", &product.ListProductsQuery{Limit: pointer.Pointer(-1)}},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				prodRepo := storage.NewMemoryProductsRepo()
				res, err := product.NewService(prodRepo).ListProducts(t.Context(), tc.query)
				assert.ErrorAs(t, err, &catalog.ValidationError{})
				assert.Nil(t, res)
			})
		}
	})
}

func TestService_GetProduct(t *testing.T) {
	var (
		fake         = faker.New()
		variantPrice = pointer.Pointer(decimal.New(fake.Int64Between(0, 20), -2))
		testVariant  = testhelpers.NewVariantMother().Random().WithPrice(variantPrice).Build()
		testProduct  = testhelpers.NewProductMother().Random().
				WithVariants([]product.Variant{testVariant}).
				WithCode("PROD001").
				Build()
	)

	t.Run("Sucessfull cases", func(t *testing.T) {
		testCases := []struct {
			name        string
			storedProds []product.Product
			productCode string
			expected    *product.GetProductResponse
		}{
			{
				name: "Expected catalog is returned",
				storedProds: []product.Product{
					testhelpers.NewProductMother().Random().Build(),
					testProduct,
					testhelpers.NewProductMother().Random().Build(),
				},
				productCode: "PROD001",
				expected: &product.GetProductResponse{
					Code:  testProduct.Code(),
					Price: testProduct.Price().InexactFloat64(),
					Category: &product.DetailedProductCategory{
						Code: testProduct.Category().Code(),
						Name: testProduct.Category().Name(),
					},
					Variants: []product.DetailedProductVariant{
						{
							Name:  testVariant.Name(),
							SKU:   testVariant.SKU(),
							Price: variantPrice.InexactFloat64(),
						},
					},
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				prodRepo := storage.NewMemoryProductsRepo(tc.storedProds...)
				svc := product.NewService(prodRepo)

				res, err := svc.GetByCode(t.Context(), testProduct.Code())
				require.NoError(t, err)

				assert.Equal(t, tc.expected, res)
			})
		}
	})
}
