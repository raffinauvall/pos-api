package routes

import (
	"pos-api/internal/category"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterCategoryRoutes(r *gin.Engine, db *gorm.DB) {

	categoryRepo := &category.Repository{DB: db}
	categoryService := &category.Service{Repo: categoryRepo}
	categoryHandler := &category.Handler{Service: categoryService}

	r.POST("/category", categoryHandler.Create)
	r.GET("/category", categoryHandler.GetAll)
	r.GET("/category/:id", categoryHandler.GetById)
	r.PUT("/category/:id", categoryHandler.Update)
	r.DELETE("/category/:id", categoryHandler.Create)
}