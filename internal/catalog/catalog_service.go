package catalog

import (
	"context"
	"fmt"
)

type CatalogService struct {
	productRepo  ProductRepository
	categoryRepo CategoryRepository
}

func NewCatalogService(pr ProductRepository, cr CategoryRepository) *CatalogService {
	return &CatalogService{
		productRepo:  pr,
		categoryRepo: cr,
	}
}

func (s *CatalogService) ListProducts(ctx context.Context) (*ListProductsResponse, error) {
	products, err := s.productRepo.GetAllProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing products from repo: %w", err)
	}

	return newListProductsResponse(products), nil
}

func (s *CatalogService) CreateCategory(ctx context.Context, command CreateCategoryCommand) error {
	category := NewCategory(command.Code, command.Name)

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return fmt.Errorf("creating category %q with code %q: %w", category.name, category.code, err)
	}

	return nil
}
