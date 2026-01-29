package storage

import (
	"context"
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type gormProduct struct {
	ID       uint            `gorm:"primaryKey"`
	Code     string          `gorm:"uniqueIndex;not null"`
	Price    decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	Variants []gormVariant   `gorm:"foreignKey:ProductID"`
}

func (p *gormProduct) TableName() string {
	return "products"
}

func (p gormProduct) ToProduct() catalog.Product {
	variants := make([]catalog.Variant, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = v.ToVariant()
	}

	return catalog.NewProduct(p.Code, p.Price, variants)
}

type gormVariant struct {
	ID        uint            `gorm:"primaryKey"`
	ProductID uint            `gorm:"not null"`
	Name      string          `gorm:"not null"`
	SKU       string          `gorm:"uniqueIndex;not null"`
	Price     decimal.Decimal `gorm:"type:decimal(10,2);null"`
}

func (v gormVariant) TableName() string {
	return "product_variants"
}

func (v gormVariant) ToVariant() catalog.Variant {
	return catalog.NewVariant(v.Name, v.SKU, v.Price)
}

type gormProductsList []gormProduct

func (pl gormProductsList) ToProductsList() []catalog.Product {
	products := make([]catalog.Product, len(pl))
	for i, p := range pl {
		products[i] = p.ToProduct()
	}

	return products
}

// GORMProductRepo implements a product repository using GORM (https://gorm.io/)
type GORMProductRepo struct {
	db *gorm.DB
}

// NewGORMProductRepo returns GORMProductRepo
func NewGORMProductRepo(db *gorm.DB) *GORMProductRepo {
	return &GORMProductRepo{
		db: db,
	}
}

// List returns all products with its variants
func (r *GORMProductRepo) List(ctx context.Context, criteria catalog.Criteria) ([]catalog.Product, error) {
	fmt.Println(criteria.Offset, criteria.Limit)
	var products gormProductsList
	// if err := r.db.Offset(criteria.Offset).Limit(criteria.Limit).Preload("Variants").Find(&products).Error; err != nil {
	if err := applyGORMCriteria(r.db, criteria).Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}

	return products.ToProductsList(), nil
}

func applyGORMCriteria(tx *gorm.DB, criteria catalog.Criteria) *gorm.DB {
	return tx.Offset(criteria.Offset).Limit(criteria.Limit)
}
