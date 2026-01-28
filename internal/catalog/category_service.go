package catalog

import (
	"context"
	"errors"
	"fmt"
)

// CategoryRepository defines the contract for implementing a category repository.
type CategoryRepository interface {
	Create(ctx context.Context, category Category) error
}

// CategoryService implements the business logic related to categories.
type CategoryService struct {
	categoryRepo CategoryRepository
}

// NewCategoryService instantiates a category service.
func NewCategoryService(cr CategoryRepository) *CategoryService {
	return &CategoryService{
		categoryRepo: cr,
	}
}

// CreateCategoryCommand defines the params needed to create a category
type CreateCategoryCommand struct {
	Code string
	Name string
}

func (c CreateCategoryCommand) Validate() error {
	if c.Code == "" {
		return errors.New("missing code param")
	}

	if c.Name == "" {
		return errors.New("missing name param")
	}

	return nil
}

func (s *CategoryService) CreateCategory(ctx context.Context, params CreateCategoryCommand) error {
	category := NewCategory(params.Code, params.Name)

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return fmt.Errorf("creating category %q with code %q: %w", category.name, category.code, err)
	}

	return nil
}
