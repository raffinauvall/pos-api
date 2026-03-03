package product

import (
	"pos-api/models"

	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func (r *Repository) Create(product *models.Product) error {
	return r.DB.Create(product).Error
}

func (r *Repository) GetAll() ([]models.Product, error) {
	var products []models.Product

	err := r.DB.Find(&products).Error
	return products, err
}

func (r *Repository) GetById(id uint) (models.Product, error) {
	var products models.Product

	err := r.DB.First(&products, id).Error
	return products, err
}

func (r *Repository) Update(product *models.Product) error {
	return r.DB.Save(product).Error
}

func (r *Repository) Delete(id uint) error {
	return r.DB.Delete(&models.Product{}, id).Error
}