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
	}( *product )

	return nil
}