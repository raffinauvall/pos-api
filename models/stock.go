package models

type Stock struct {
	ID uint `gorm:"primaryKey" json:"id"`
	ProductID uint `json:"product_id"`
	Change int `json:"change"`
	Note string `json:"note"`

	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}