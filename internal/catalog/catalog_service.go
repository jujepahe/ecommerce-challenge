package catalog

import (
	"context"
	"errors"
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

type ListProductsQuery struct {
	Offset *int
	Limit  *int
}

func (s *CatalogService) ListProducts(ctx context.Context, query ListProductsQuery) (*ListProductsResponse, error) {
	criteria, err := NewCriteria(query.Offset, query.Limit)
	if err != nil {
		fmt.Println(errors.As(fmt.Errorf("asdf %w", err), &ValidationError{}))
		return nil, fmt.Errorf("building list products criteria: %w", err)
	}

	products, err := s.productRepo.List(ctx, criteria)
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
