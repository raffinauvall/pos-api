package routes

import (
	"pos-api/internal/product"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterProductRoutes(r *gin.Engine, db *gorm.DB) {

	productRepo := &product.Repository{DB: db}
	productService := &product.Service{Repo: productRepo}
	productHandler := &product.Handler{Service: productService}

	r.POST("/products", productHandler.Create)
	r.GET("/products", productHandler.GetAll)
	r.GET("/products/:id", productHandler.GetByID)
	r.PUT("/products/:id", productHandler.Update)
	r.DELETE("/products/:id", productHandler.Create)
}