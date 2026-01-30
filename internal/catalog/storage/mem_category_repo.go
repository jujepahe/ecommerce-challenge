package storage

import (
	"context"
	"sync"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

// MemoryCategoryRepo defines an in memory implementation of Category's repository for testing purposes.
// It's imlementes usign a map to simplify current use cases.
type MemoryCategoryRepo struct {
	data map[string]catalog.Category
	mu   *sync.RWMutex
}

// NewMemoryCategoryRepo returns and instance of MemoryCategoryRepo.
func NewMemoryCategoryRepo(categories ...catalog.Category) *MemoryCategoryRepo {
	data := make(map[string]catalog.Category, len(categories))

	for _, c := range categories {
		data[c.Code()] = c
	}

	return &MemoryCategoryRepo{
		data: data,
		mu:   &sync.RWMutex{},
	}
}

func (r *MemoryCategoryRepo) Create(ctx context.Context, category catalog.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.data[category.Code()]
	if exists {
		return catalog.NewAlreadyExistsErrorf("category with code %q already exists", category.Code())
	}

	r.data[category.Code()] = category

	return nil
}

// List returns all categorys.
func (r *MemoryCategoryRepo) List(ctx context.Context) ([]catalog.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categories := make([]catalog.Category, 0, len(r.data))
	for _, p := range r.data {
		categories = append(categories, p)
	}

	return categories, nil
}
