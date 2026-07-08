package model

import (
	"time"
)

type Category struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	Icon      string    `gorm:"size:200" json:"icon"`
	Desc      string    `gorm:"size:200" json:"desc"`
	Sort      int       `gorm:"default:0" json:"sort"`
	Status    int       `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	ParentID  uint      `gorm:"default:0" json:"parentId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Children  []Category `gorm:"-" json:"children,omitempty"`
}

type Product struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Sn          string    `gorm:"uniqueIndex;size:50" json:"sn"`
	CategoryID  uint      `gorm:"index" json:"categoryId"`
	Category    Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	MarketPrice float64   `gorm:"type:decimal(10,2)" json:"marketPrice"`
	Stock       int       `gorm:"default:0" json:"stock"`
	Unit        string    `gorm:"size:20" json:"unit"` // 束/盆/枝
	Image       string    `gorm:"size:500" json:"image"`
	Images      string    `gorm:"type:text" json:"images"` // JSON 数组
	Description string    `gorm:"type:text" json:"description"`
	Detail      string    `gorm:"type:longtext" json:"detail"` // 富文本
	Sales       int       `gorm:"default:0" json:"sales"`
	Sort        int       `gorm:"default:0" json:"sort"`
	Status      int       `gorm:"default:1" json:"status"` // 1:上架 0:下架
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ProductImage struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	ProductID uint      `gorm:"index" json:"productId"`
	URL       string    `gorm:"size:500" json:"url"`
	Sort      int       `gorm:"default:0" json:"sort"`
	CreatedAt time.Time `json:"createdAt"`
}
