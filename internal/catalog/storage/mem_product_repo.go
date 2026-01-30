package storage

import (
	"context"
	"sync"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
)

// MemoryProductsRepo defines an in memory implementation of Products repository for testing purposes
type MemoryProductsRepo struct {
	data []product.Product
	mu   *sync.RWMutex
}

// NewMemoryProductsRepo returns and instance of MemoryProductsRepo
func NewMemoryProductsRepo(products ...product.Product) *MemoryProductsRepo {
	return &MemoryProductsRepo{
		data: products,
		mu:   &sync.RWMutex{},
	}
}

// List returns all products with its variants
func (r *MemoryProductsRepo) List(ctx context.Context, criteria *catalog.Criteria) ([]product.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if criteria == nil {
		return r.data, nil
	}

	if len(r.data) <= criteria.Offset() {
		return []product.Product{}, nil
	}

	filteredData := make([]product.Product, 0, len(r.data))
	for _, p := range r.data {
		if r.matchCriteria(p, criteria) {
			filteredData = append(filteredData, p)
		}
	}

	lastResult := min(criteria.Offset()+criteria.Limit(), len(filteredData))

	return filteredData[criteria.Offset():lastResult], nil
}

func (r *MemoryProductsRepo) GetByCode(ctx context.Context, code string) (*product.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.data {
		if p.Code() == code {
			return &p, nil
		}
	}

	return nil, catalog.NewNotFoundErrorf("product with code %q not found", code)
}

func (r *MemoryProductsRepo) matchCriteria(product product.Product, criteria *catalog.Criteria) bool {
	for _, filter := range criteria.Filters() {
		switch filter.Field {
		case "category":
			if product.Category() == nil {
				return false
			}
			if product.Category().Code() != filter.Value {
				return false
			}
		case "price":
			if product.Price().InexactFloat64() >= float64(filter.Value.(int)) {
				return false
			}
		}
	}

	return true
}
