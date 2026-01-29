package storage

import (
	"context"
	"sync"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
)

// MemoryProductsRepo defines an in memory implementation of Products repository for testing purposes
type MemoryProductsRepo struct {
	data map[string]catalog.Product
	mu   *sync.RWMutex
}

// NewMemoryProductsRepo returns and instance of MemoryProductsRepo
func NewMemoryProductsRepo(products ...catalog.Product) *MemoryProductsRepo {
	data := make(map[string]catalog.Product, len(products))

	for _, p := range products {
		data[p.Code()] = p
	}

	return &MemoryProductsRepo{
		data: data,
		mu:   &sync.RWMutex{},
	}
}

// List returns all products with its variants
func (r *MemoryProductsRepo) List(ctx context.Context, criteria *catalog.Criteria) ([]catalog.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]catalog.Product, 0, len(r.data))

	for _, p := range r.data {
		products = append(products, p)
	}

	if criteria == nil {
		return products, nil
	}

	if len(r.data) <= criteria.Offset() {
		return []catalog.Product{}, nil
	}

	lastResult := criteria.Offset() + criteria.Limit()
	if lastResult >= len(products) {
		lastResult = len(products)
	}

	return products[criteria.Offset():lastResult], nil
}
