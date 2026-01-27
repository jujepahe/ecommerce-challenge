package storage

import (
	"context"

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

	return catalog.New(p.ID, p.Code, p.Price, variants)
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
	return catalog.NewVariant(v.ID, v.ProductID, v.Name, v.SKU, v.Price)
}

type gormProductsList []gormProduct

func (pl gormProductsList) ToProductsList() []catalog.Product {
	products := make([]catalog.Product, len(pl))
	for i, p := range pl {
		products[i] = p.ToProduct()
	}

	return products
}

// GORMProductsRepo implements a product repository using GORM (https://gorm.io/)
type GORMProductsRepo struct {
	db *gorm.DB
}

// NewGORMProductsRepo returns GORMProductsRepo
func NewGORMProductsRepo(db *gorm.DB) *GORMProductsRepo {
	return &GORMProductsRepo{
		db: db,
	}
}

// GetAllProducts returns all products with its variants
func (r *GORMProductsRepo) GetAllProducts(ctx context.Context) ([]catalog.Product, error) {
	var products gormProductsList
	if err := r.db.Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}

	return products.ToProductsList(), nil
}
