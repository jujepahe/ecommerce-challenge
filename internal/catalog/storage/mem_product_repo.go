package storage

import (
	"context"
	"sync"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

// MemoryProductsRepo defines an in memory implementation of Products repository for testing purposes
type MemoryProductsRepo struct {
	data []catalog.Product
	mu   *sync.RWMutex
}

// NewMemoryProductsRepo returns and instance of MemoryProductsRepo
func NewMemoryProductsRepo(products ...catalog.Product) *MemoryProductsRepo {
	return &MemoryProductsRepo{
		data: products,
		mu:   &sync.RWMutex{},
	}
}

// List returns all products with its variants
func (r *MemoryProductsRepo) List(ctx context.Context, criteria *catalog.Criteria) ([]catalog.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if criteria == nil {
		return r.data, nil
	}

	if len(r.data) <= criteria.Offset() {
		return []catalog.Product{}, nil
	}

	lastResult := min(criteria.Offset()+criteria.Limit(), len(r.data))

	return r.data[criteria.Offset():lastResult], nil
}

func (r *MemoryProductsRepo) GetByCode(ctx context.Context, code string) (*catalog.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.data {
		if p.Code() == code {
			return &p, nil
		}
	}

	return nil, catalog.NewNotFoundErrorf("product with code %q not found", code)
}
