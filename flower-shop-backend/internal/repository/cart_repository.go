package repository

import (
	"flower-shop-backend/internal/model"
	"flower-shop-backend/pkg/database"
)

type CartRepository struct{}

func NewCartRepository() *CartRepository {
	return &CartRepository{}
}

func (r *CartRepository) Create(cart *model.Cart) error {
	return database.DB.Create(cart).Error
}

func (r *CartRepository) FindByUserID(userID uint) ([]model.Cart, error) {
	var carts []model.Cart
	err := database.DB.Preload("Product").Where("user_id = ?", userID).Find(&carts).Error
	return carts, err
}

func (r *CartRepository) FindByProductID(userID, productID uint) (*model.Cart, error) {
	var cart model.Cart
	err := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *CartRepository) Update(cart *model.Cart) error {
	return database.DB.Save(cart).Error
}

func (r *CartRepository) Delete(userID, productID uint) error {
	return database.DB.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&model.Cart{}).Error
}

func (r *CartRepository) DeleteByID(id uint) error {
	return database.DB.Delete(&model.Cart{}, id).Error
}

func (r *CartRepository) AddOrUpdate(userID uint, productID uint, quantity int) error {
	var cart model.Cart
	err := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&cart).Error
	if err != nil {
		cart.UserID = userID
		cart.ProductID = productID
		cart.Quantity = quantity
		return database.DB.Create(&cart).Error
	}
	cart.Quantity += quantity
	return database.DB.Save(&cart).Error
}

func (r *CartRepository) GetCartCount(userID uint) (int64, error) {
	var count int64
	err := database.DB.Model(&model.Cart{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}
