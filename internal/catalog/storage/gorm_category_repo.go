package storage

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"gorm.io/gorm"
)

type gormCategory struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (p *gormCategory) TableName() string {
	return "categories"
}

func (p gormCategory) ToCategory() catalog.Category {
	return catalog.NewCategory(p.Code, p.Name)
}

type gormCategoriesList []gormCategory

func (pl gormCategoriesList) ToCategoriesList() []catalog.Category {
	categories := make([]catalog.Category, len(pl))
	for i, p := range pl {
		categories[i] = p.ToCategory()
	}

	return categories
}

// GORMCategoryRepo implements a category repository using GORM (https://gorm.io/)
type GORMCategoryRepo struct {
	db *gorm.DB
}

// NewGORMCategoryRepo returns GORMCategoryRepo
func NewGORMCategoryRepo(db *gorm.DB) *GORMCategoryRepo {
	return &GORMCategoryRepo{
		db: db,
	}
}

// GetAllCategories returns all categories with its variants
func (r *GORMCategoryRepo) GetAllCategories(ctx context.Context) ([]catalog.Category, error) {
	var categories gormCategoriesList
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories.ToCategoriesList(), nil
}

func (r *GORMCategoryRepo) Create(ctx context.Context, category catalog.Category) error {
	return nil
}
