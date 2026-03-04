package category

import (
	"pos-api/models"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func (r *Repository) Create(category *models.Category) error {
	return r.DB.Create(category).Error
}

func (r *Repository) GetAll() ([]models.Category, error) {
	var categories []models.Category
	err := r.DB.Find(&categories).Error
	return categories, err
}

func (r *Repository) GetById(id uint) (models.Category, error) {
	var category models.Category
	err := r.DB.First(&category, id).Error
	return category, err
}

func (r *Repository) Update(category *models.Category) error {
	return r.DB.Save(category).Error
}

func (r *Repository) Delete(id uint) error {
	return r.DB.Delete(&models.Category{}, id).Error
}