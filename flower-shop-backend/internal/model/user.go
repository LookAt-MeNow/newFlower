package model

import (
	"time"
)

type User struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	OpenID       string    `gorm:"uniqueIndex;size:128" json:"openid"`
	Nickname     string    `gorm:"size:100" json:"nickname"`
	AvatarURL    string    `gorm:"size:500" json:"avatarUrl"`
	Phone        string    `gorm:"size:20" json:"phone"`
	Gender       int       `gorm:"default:0" json:"gender"` // 0:未知 1:男 2:女
	Birthday     string    `gorm:"size:20" json:"birthday"`
	Role         string    `gorm:"size:20;default:user" json:"role"` // user:用户 admin:管理员
	Status       int       `gorm:"default:1" json:"status"` // 1:正常 0:禁用
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Cart         Cart      `gorm:"foreignKey:UserID" json:"cart,omitempty"`
	Addresses    []Address `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	Orders       []Order   `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}

type Address struct {
	ID          uint   `gorm:"primarykey" json:"id"`
	UserID      uint   `gorm:"index" json:"userId"`
	ContactName string `gorm:"size:50" json:"contactName"`
	Phone       string `gorm:"size:20" json:"phone"`
	Province    string `gorm:"size:50" json:"province"`
	City        string `gorm:"size:50" json:"city"`
	District    string `gorm:"size:50" json:"district"`
	Detail      string `gorm:"size:200" json:"detail"`
	IsDefault   int    `gorm:"default:0" json:"isDefault"` // 1:默认 0:非默认
	Status      int    `gorm:"default:1" json:"status"`    // 1:正常 0:删除
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
