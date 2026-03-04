package main

import (
	"pos-api/config"
	"pos-api/models"
	"pos-api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load("../.env")

	db := config.ConnectDB()

	_ = db 
	db.AutoMigrate(
	&models.Category{},
	&models.Product{},
	&models.Order{},
	&models.OrderItems{},
)

	r := gin.Default()
	routes.RegisterProductRoutes(r, db)
	routes.RegisterCategoryRoutes(r, db)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "POS API Is running...",
		})
	})

	r.Run(":8080")
}