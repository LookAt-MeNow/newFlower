package model

import (
	"time"
)

type Order struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	OrderNo         string    `gorm:"uniqueIndex;size:64" json:"orderNo"`
	UserID          uint      `gorm:"index" json:"userId"`
	TotalAmount     float64   `gorm:"type:decimal(10,2);not null" json:"totalAmount"`
	DiscountAmount  float64   `gorm:"type:decimal(10,2);default:0" json:"discountAmount"`
	PayAmount       float64   `gorm:"type:decimal(10,2);not null" json:"payAmount"`
	PayType         int       `gorm:"default:1" json:"payType"` // 1:微信支付
	PayStatus       int       `gorm:"default:0" json:"payStatus"` // 0:未支付 1:已支付 2:支付失败
	PayTime         *time.Time `json:"payTime"`
	TradeNo         string    `gorm:"size:64" json:"tradeNo"` // 微信交易号
	Status          int       `gorm:"default:0" json:"status"` // 0:待支付 1:待发货 2:已发货 3:已完成 4:已取消 5:已退款
	Remark          string    `gorm:"size:200" json:"remark"`
	ReceiverName    string    `gorm:"size:50" json:"receiverName"`
	ReceiverPhone   string    `gorm:"size:20" json:"receiverPhone"`
	ReceiverAddress string    `gorm:"size:200" json:"receiverAddress"`
	Postscript      string    `gorm:"size:200" json:"postscript"`
	ExpressCompany  string    `gorm:"size:50" json:"expressCompany"`
	ExpressNo       string    `gorm:"size:50" json:"expressNo"`
	ShipTime        *time.Time `json:"shipTime"`
	FinishTime      *time.Time `json:"finishTime"`
	CancelTime      *time.Time `json:"cancelTime"`
	CancelReason    string    `gorm:"size:200" json:"cancelReason"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	OrderItems      []OrderItem `gorm:"foreignKey:OrderID" json:"orderItems,omitempty"`
	User            User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type OrderItem struct {
	ID        uint    `gorm:"primarykey" json:"id"`
	OrderID   uint    `gorm:"index" json:"orderId"`
	ProductID uint    `json:"productId"`
	ProductName string `gorm:"size:100" json:"productName"`
	Image     string  `gorm:"size:500" json:"image"`
	Price     float64 `gorm:"type:decimal(10,2)" json:"price"`
	Quantity  int     `json:"quantity"`
	Total     float64 `gorm:"type:decimal(10,2)" json:"total"`
	CreatedAt time.Time `json:"createdAt"`
}

type OrderStatusHistory struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	OrderID   uint      `gorm:"index" json:"orderId"`
	Status    int       `json:"status"`
	Remark    string    `gorm:"size:200" json:"remark"`
	CreatedAt time.Time `json:"createdAt"`
}
