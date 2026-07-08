package model

import (
	"time"
)

type Role struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex" json:"name"`
	Desc        string    `gorm:"size:200" json:"desc"`
	Status      int       `gorm:"default:1" json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Permissions []Permission `gorm:"foreignKey:RoleID" json:"permissions,omitempty"`
}

type Permission struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"size:50;uniqueIndex" json:"name"`
	Desc      string    `gorm:"size:200" json:"desc"`
	Path      string    `gorm:"size:100" json:"path"`
	Method    string    `gorm:"size:10" json:"method"` // GET, POST, PUT, DELETE
	RoleID    uint      `gorm:"index" json:"roleId"`
	CreatedAt time.Time `json:"createdAt"`
}
