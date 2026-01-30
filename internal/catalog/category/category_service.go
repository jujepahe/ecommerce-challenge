package category

import (
	"context"
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

// Repository defines the contract for implementing a category repository.
type Repository interface {
	// List returns all categories
	List(ctx context.Context) ([]Category, error)
	// Create creates a category in repository
	Create(ctx context.Context, category Category) error
}

// Service implements the business logic related to categories.
type Service struct {
	categoryRepo Repository
}

// NewService instantiates a category service.
func NewService(cr Repository) *Service {
	return &Service{
		categoryRepo: cr,
	}
}

type ListCategoriesResponse struct {
	Categories []ListedCategory `json:"categories"`
}

type ListedCategory struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (s *Service) ListCategories(ctx context.Context) (*ListCategoriesResponse, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing categories: %w", err)
	}

	return newListCategoriesResponse(categories), err
}

// CreateCategoryCommand defines the params needed to create a category
type CreateCategoryCommand struct {
	Code string
	Name string
}

func (c CreateCategoryCommand) Validate() error {
	if c.Code == "" {
		return catalog.NewValidationError("missing category code")
	}

	if c.Name == "" {
		return catalog.NewValidationError("missing category name")
	}

	return nil
}

func (s *Service) CreateCategory(ctx context.Context, params CreateCategoryCommand) error {
	if err := params.Validate(); err != nil {
		return err
	}

	category := New(params.Code, params.Name)

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return fmt.Errorf("creating category %q with code %q: %w", category.name, category.code, err)
	}

	return nil
}

func newListCategoriesResponse(categories []Category) *ListCategoriesResponse {
	listedCategories := make([]ListedCategory, len(categories))

	for i, c := range categories {
		listedCategories[i] = ListedCategory{
			Code: c.Code(),
			Name: c.Name(),
		}
	}

	return &ListCategoriesResponse{
		Categories: listedCategories,
	}
}
