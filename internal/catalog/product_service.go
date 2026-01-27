package catalog

import (
	"context"

	"github.com/shopspring/decimal"
)

// ProductService implements the application logic of the product domain
type ProductService struct {
	productRepo Repository
}

// NewService creates a product Service
func NewService(pr Repository) *ProductService {
	return &ProductService{
		productRepo: pr,
	}
}

type ListProductsResponse struct {
	Products []ListedProduct
}

func NewListProductsResponse(products []Product) *ListProductsResponse {
	listedProducts := make([]ListedProduct, len(products))
	for i, p := range products {
		listedProducts[i] = ListedProduct{Code: p.Code, Price: p.Price}
	}

	return &ListProductsResponse{
		Products: listedProducts,
	}
}

type ListedProduct struct {
	Code  string
	Price decimal.Decimal
}

// ListProducts returns all existing products
func (s *ProductService) ListProducts(ctx context.Context) (*ListProductsResponse, error) {
	products, err := s.productRepo.GetAllProducts(ctx)
	if err != nil {
		return nil, err
	}

	return NewListProductsResponse(products), nil
}
