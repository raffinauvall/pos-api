package category

import (
	"fmt"
	"pos-api/models"
)

type Service struct {
	Repo *Repository
}

func (s *Service) Create(category *models.Category) error {

	if category.Name == "" {
		return fmt.Errorf("category name is required")
	}

	return s.Repo.Create(category)
}

func (s *Service) GetAll() ([]models.Category, error) {
	return s.Repo.GetAll()
}

func (s *Service) GetById(id uint) (models.Category, error) {

	category, err := s.Repo.GetById(id)
	if err != nil {
		return category, fmt.Errorf("category not found")
	}

	return category, nil
}

func (s *Service) Update(category *models.Category) error {

	existingCategory, err := s.Repo.GetById(category.ID)
	if err != nil {
		return fmt.Errorf("category not found")
	}

	if category.Name == "" {
		return fmt.Errorf("category name is required")
	}

	existingCategory.Name = category.Name

	return s.Repo.Update(&existingCategory)
}

func (s *Service) Delete(id uint) error {

	_, err := s.Repo.GetById(id)
	if err != nil {
		return fmt.Errorf("category not found")
	}

	return s.Repo.Delete(id)
}