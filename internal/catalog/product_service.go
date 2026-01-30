package catalog

import (
	"context"
	"fmt"
)

// ProductRepository defines the contract for implementing a product repository.
type ProductRepository interface {
	List(ctx context.Context, criteria *Criteria) ([]Product, error)
	GetByCode(ctx context.Context, code string) (*Product, error)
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
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}

// ListProductsResponse defines the product's service list use case response.
type ListProductsResponse struct {
	Products []ListedProduct `json:"products"`
}

func newListProductsResponse(products []Product) *ListProductsResponse {
	listedProducts := make([]ListedProduct, len(products))
	for i, p := range products {
		listedProducts[i] = ListedProduct{Code: p.Code(), Price: p.Price().InexactFloat64()}
	}

	return &ListProductsResponse{
		Products: listedProducts,
	}
}

// ListProducts returns all existing products
func (s *ProductService) ListProducts(ctx context.Context, query *ListProductsQuery) (*ListProductsResponse, error) {
	criteria, err := CriteriaFromProductsQuery(query)
	if err != nil {
		return nil, fmt.Errorf("building list products criteria: %w", err)
	}

	products, err := s.productRepo.List(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("listing products from repo: %w", err)
	}

	return newListProductsResponse(products), nil
}

type GetProductResponse struct {
	Code     string                   `json:"code"`
	Price    float64                  `json:"price"`
	Category *DetailedProductCategory `json:"category"`
	Variants []DetailedProductVariant `json:"variants"`
}

type DetailedProductCategory struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type DetailedProductVariant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

func newDetailedProductResponse(p *Product) *GetProductResponse {
	variants := make([]DetailedProductVariant, len(p.variants))
	for i, v := range p.variants {
		variants[i] = DetailedProductVariant{
			Name:  v.Name(),
			SKU:   v.SKU(),
			Price: v.Price(*p).InexactFloat64(),
		}
	}

	var category *DetailedProductCategory
	if p.Category() != nil {
		category = &DetailedProductCategory{
			Code: p.Category().Code(),
			Name: p.Category().Name(),
		}
	}

	return &GetProductResponse{
		Code:     p.Code(),
		Price:    p.Price().InexactFloat64(),
		Variants: variants,
		Category: category,
	}
}

func (s *ProductService) GetByCode(ctx context.Context, code string) (*GetProductResponse, error) {
	p, err := s.productRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	return newDetailedProductResponse(p), nil
}
