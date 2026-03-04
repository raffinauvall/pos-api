package product

import (
	"fmt"
	"pos-api/models"
)

type Service struct {
	Repo *Repository
}

func (s *Service) Create(product *models.Product) error {

	if product.Price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}

	if product.Stock < 0 {
		return fmt.Errorf("stock cannot be negative")
	}

	err := s.Repo.Create(product)
	if err != nil {
		return err
	}

	go func(p models.Product) {
		fmt.Println("🚀 Background log:", p.Name)
	}(*product)

	return nil
}

func (s *Service) GetAll() ([]models.Product, error) {
	return s.Repo.GetAll()
}

func (s *Service) GetByID(id uint) (models.Product, error) {

	product, err := s.Repo.GetById(id)
	if err != nil {
		return product, err
	}

	return product, nil
}

func (s *Service) Update(product *models.Product) error {

	existingProduct, err := s.Repo.GetById(product.ID)
	if err != nil {
		return fmt.Errorf("product not found")
	}

	if product.Price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}

	if product.Stock < 0 {
		return fmt.Errorf("stock cannot be negative")
	}

	existingProduct.Name = product.Name
	existingProduct.Price = product.Price
	existingProduct.Stock = product.Stock
	existingProduct.CategoryId = product.CategoryId

	return s.Repo.Update(&existingProduct)
}

func (s *Service) Delete(id uint) error {

	_, err := s.Repo.GetById(id)
	if err != nil {
		return fmt.Errorf("product not found")
	}

	return s.Repo.Delete(id)
}