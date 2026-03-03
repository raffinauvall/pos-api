package models

type OrderItems struct {
	ID uint `gorm:"primaryKey" json:"id"`
	OrderID uint `json:"order_id"`
	ProductID uint `json:"product_id"`
	Quantity int `json:"quanitity"`
	Price float64 `json:"price"`

	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}