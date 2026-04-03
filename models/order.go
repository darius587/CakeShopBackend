package models

type Order struct {
	ID         uint `json:"id" gorm:"primaryKey"`
	CustomerID uint `json:"customer_id"`
	CakeID     uint `json:"cake_id"`
	Quantity   int  `json:"quantity"`

	Customer Customer `json:"customer" gorm:"foreignKey:CustomerID"`
	Cake     Cake     `json:"cake" gorm:"foreignKey:CakeID"`
}
