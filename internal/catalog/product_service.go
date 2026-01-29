package catalog

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
)

// ProductRepository defines the contract for implementing a product repository.
type ProductRepository interface {
	List(ctx context.Context, criteria Criteria) ([]Product, error)
}

// ProductService implements the application logic of the product domain.
type ProductService struct {
	productRepo ProductRepository
}

// NewProductService instantiates a product service.
func NewProductService(pr ProductRepository) *ProductService {
	return &ProductService{
		productRepo: pr,
	}
}

// ListedProduct represents a product in a listing context.
type ListedProduct struct {
	Code  string
	Price decimal.Decimal
}

// ListProductsResponse defines the product's service list use case response.
type ListProductsResponse struct {
	Products []ListedProduct
}

func newListProductsResponse(products []Product) *ListProductsResponse {
	listedProducts := make([]ListedProduct, len(products))
	for i, p := range products {
		listedProducts[i] = ListedProduct{Code: p.Code(), Price: p.Price()}
	}

	return &ListProductsResponse{
		Products: listedProducts,
	}
}

// ListProducts returns all existing products
func (s *ProductService) ListProducts(ctx context.Context, query ListProductsQuery) (*ListProductsResponse, error) {
	criteria, err := NewCriteria(query.Offset, query.Limit)
	if err != nil {
		return nil, fmt.Errorf("building list products criteria: %w", err)
	}

	products, err := s.productRepo.List(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("listing products from repo: %w", err)
	}

	return newListProductsResponse(products), nil
}
