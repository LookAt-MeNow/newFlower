package repository

import (
	"flower-shop-backend/internal/model"
	"flower-shop-backend/pkg/database"
	"time"
)

type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

func (r *OrderRepository) Create(order *model.Order) error {
	return database.DB.Create(order).Error
}

func (r *OrderRepository) CreateOrderItems(items []model.OrderItem) error {
	return database.DB.Create(&items).Error
}

func (r *OrderRepository) FindByID(id uint) (*model.Order, error) {
	var order model.Order
	err := database.DB.Preload("OrderItems").Preload("User").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) FindByOrderNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := database.DB.Preload("OrderItems").Preload("User").Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) FindByUserID(userID uint, page, pageSize int, status *int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := database.DB.Model(&model.Order{}).Where("user_id = ?", userID)
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	query.Count(&total)
	err := query.Preload("OrderItems").Order("created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepository) Update(order *model.Order) error {
	return database.DB.Save(order).Error
}

func (r *OrderRepository) UpdatePayStatus(orderNo string, payStatus int, tradeNo string, payTime *time.Time) error {
	updateData := map[string]interface{}{
		"pay_status": payStatus,
		"trade_no":   tradeNo,
	}
	if payTime != nil {
		updateData["pay_time"] = payTime
	}
	if payStatus == 1 {
		updateData["status"] = 1 // 已支付，状态改为待发货
	}
	return database.DB.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(updateData).Error
}

func (r *OrderRepository) UpdateStatus(orderNo string, status int) error {
	return database.DB.Model(&model.Order{}).Where("order_no = ?", orderNo).Update("status", status).Error
}

func (r *OrderRepository) Ship(orderNo, expressCompany, expressNo string, shipTime *time.Time) error {
	return database.DB.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(map[string]interface{}{
		"status":         2,
		"express_company": expressCompany,
		"express_no":     expressNo,
		"ship_time":      shipTime,
	}).Error
}

func (r *OrderRepository) Finish(orderNo string, finishTime *time.Time) error {
	return database.DB.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(map[string]interface{}{
		"status":      3,
		"finish_time": finishTime,
	}).Error
}

func (r *OrderRepository) Cancel(orderNo, reason string, cancelTime *time.Time) error {
	return database.DB.Model(&model.Order{}).Where("order_no = ?", orderNo).Updates(map[string]interface{}{
		"status":        4,
		"cancel_reason": reason,
		"cancel_time":   cancelTime,
	}).Error
}

func (r *OrderRepository) FindOrders(page, pageSize int, status *int, startTime, endTime *time.Time) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := database.DB.Model(&model.Order{}).Preload("User").Preload("OrderItems")

	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if startTime != nil && endTime != nil {
		query = query.Where("created_at BETWEEN ? AND ?", *startTime, *endTime)
	}

	query.Count(&total)
	err := query.Order("created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepository) GetOrderStats(startTime, endTime time.Time) (totalOrders int64, totalAmount float64, err error) {
	query := database.DB.Model(&model.Order{}).Where("pay_status = 1 AND pay_time BETWEEN ? AND ?", startTime, endTime)
	query.Count(&totalOrders)
	err = query.Select("SUM(pay_amount)").Scan(&totalAmount).Error
	return
}

func (r *OrderRepository) GetHotProducts(limit int) ([]model.Product, error) {
	var products []model.Product
	err := database.DB.Model(&model.Product{}).Where("status = 1").Order("sales DESC").Limit(limit).Find(&products).Error
	return products, err
}

func (r *OrderRepository) CreateStatusHistory(history *model.OrderStatusHistory) error {
	return database.DB.Create(history).Error
}
