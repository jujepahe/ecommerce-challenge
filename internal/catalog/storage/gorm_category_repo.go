package storage

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"gorm.io/gorm"
)

type gormCategory struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func NewGORMCategory(c catalog.Category) *gormCategory {
	return &gormCategory{
		Code: c.Code(),
		Name: c.Name(),
	}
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

// List returns all categories
func (r *GORMCategoryRepo) List(ctx context.Context) ([]catalog.Category, error) {
	var categories gormCategoriesList
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories.ToCategoriesList(), nil
}

// Create creates a category in database. If the a category with the same code exists, returns
// catalog.AlreadyExistsError.
func (r *GORMCategoryRepo) Create(ctx context.Context, category catalog.Category) error {
	if err := r.db.Create(NewGORMCategory(category)).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return catalog.NewAlreadyExistsErrorf("category with code %q already exists", category.Code())
		}
		return err
	}
	return nil
}
