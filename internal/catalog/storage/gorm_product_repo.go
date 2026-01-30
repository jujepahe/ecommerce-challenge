package storage

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/category"
	"github.com/mytheresa/go-hiring-challenge/internal/catalog/product"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type gormProduct struct {
	ID         uint            `gorm:"primaryKey"`
	Code       string          `gorm:"uniqueIndex;not null"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	Variants   []gormVariant   `gorm:"foreignKey:ProductID"`
	CategoryID uint
	Category   *gormCategory `gorm:"foreignKey:CategoryID"`
}

func (p *gormProduct) TableName() string {
	return "products"
}

func (p gormProduct) ToProduct() product.Product {
	variants := make([]product.Variant, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = v.ToVariant()
	}

	var category *category.Category
	if p.Category != nil {
		c := p.Category.ToCategory()
		category = &c
	}

	return product.New(p.Code, p.Price, variants, category)
}

type gormVariant struct {
	ID        uint             `gorm:"primaryKey"`
	ProductID uint             `gorm:"not null"`
	Name      string           `gorm:"not null"`
	SKU       string           `gorm:"uniqueIndex;not null"`
	Price     *decimal.Decimal `gorm:"type:decimal(10,2);null"`
}

func (v gormVariant) TableName() string {
	return "product_variants"
}

func (v gormVariant) ToVariant() product.Variant {
	return product.NewVariant(v.Name, v.SKU, v.Price)
}

type gormProductsList []gormProduct

func (pl gormProductsList) ToProductsList() []product.Product {
	products := make([]product.Product, len(pl))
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
func (r *GORMProductRepo) List(ctx context.Context, criteria *catalog.Criteria) ([]product.Product, error) {
	var products gormProductsList

	if err := applyGORMCriteria(r.db, criteria).Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}

	return products.ToProductsList(), nil
}

// GetByCode returns product with its variants. If not found, returns product.NotFoundError.
func (r *GORMProductRepo) GetByCode(ctx context.Context, code string) (*product.Product, error) {
	var product *gormProduct
	if err := r.db.Preload("Variants").Preload("Category").Where("code = ?", code).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, catalog.NewNotFoundErrorf("product with code %q not found", code)
		}
		return nil, err
	}

	p := product.ToProduct()

	return &p, nil
}

func applyGORMCriteria(tx *gorm.DB, criteria *catalog.Criteria) *gorm.DB {
	if criteria == nil {
		return tx
	}

	for _, f := range criteria.Filters() {
		if f.Field == "category" {
			tx = tx.Joins("JOIN categories c ON c.id = products.category_id")

			if f.OP == "EQ" {
				tx = tx.Where("c.code = ?", f.Value)
			}
		}
		if f.Field == "price" {
			if f.OP == "LT" {
				tx = tx.Where("price < ?", f.Value)
			}
		}
	}

	return tx.Offset(criteria.Offset()).Limit(criteria.Limit())
}
