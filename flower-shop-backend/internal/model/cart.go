package model

import (
	"time"
)

type Cart struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_user_product" json:"userId"`
	ProductID uint      `gorm:"uniqueIndex:idx_user_product" json:"productId"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Product   Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

type CartItem struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"productId"`
	ProductName string `json:"productName"`
	Image     string  `json:"image"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
	Stock     int     `json:"stock"`
	Sales     int     `json:"sales"`
}
