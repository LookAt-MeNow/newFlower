package repository

import (
	"encoding/json"
	"flower-shop-backend/internal/model"
	"flower-shop-backend/pkg/database"
	"flower-shop-backend/pkg/redis"
	"fmt"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *model.User) error {
	return database.DB.Create(user).Error
}

func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := database.DB.Preload("Cart.Product").Preload("Addresses").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByOpenID(openid string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("openid = ?", openid).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(user *model.User) error {
	return database.DB.Save(user).Error
}

func (r *UserRepository) UpdatePhone(userID uint, phone string) error {
	return database.DB.Model(&model.User{}).Where("id = ?", userID).Update("phone", phone).Error
}

func (r *UserRepository) FindUsers(page, pageSize int, status *int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := database.DB.Model(&model.User{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	query.Count(&total)
	err := query.Order("created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) Delete(id uint) error {
	return database.DB.Delete(&model.User{}, id).Error
}

func (r *UserRepository) CreateAddress(address *model.Address) error {
	if address.IsDefault == 1 {
		database.DB.Model(&model.Address{}).Where("user_id = ? AND is_default = 1", address.UserID).Update("is_default", 0)
	}
	return database.DB.Create(address).Error
}

func (r *UserRepository) FindAddresses(userID uint) ([]model.Address, error) {
	var addresses []model.Address
	err := database.DB.Where("user_id = ? AND status = 1", userID).Order("is_default DESC, created_at DESC").Find(&addresses).Error
	return addresses, err
}

func (r *UserRepository) FindAddressByID(id, userID uint) (*model.Address, error) {
	var address model.Address
	err := database.DB.Where("id = ? AND user_id = ? AND status = 1", id, userID).First(&address).Error
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (r *UserRepository) UpdateAddress(address *model.Address) error {
	if address.IsDefault == 1 {
		database.DB.Model(&model.Address{}).Where("user_id = ? AND id != ?", address.UserID, address.ID).Update("is_default", 0)
	}
	return database.DB.Save(address).Error
}

func (r *UserRepository) DeleteAddress(id, userID uint) error {
	return database.DB.Model(&model.Address{}).Where("id = ? AND user_id = ?", id, userID).Update("status", 0).Error
}

func (r *UserRepository) SetUserCache(user *model.User) error {
	key := fmt.Sprintf("user:%d", user.ID)
	return redis.Set(key, user, 3600)
}

func (r *UserRepository) GetUserCache(openid string) (*model.User, error) {
	key := fmt.Sprintf("openid:%s", openid)
	data, err := redis.Get(key)
	if err != nil {
		return nil, err
	}
	var user model.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) DeleteUserCache(userID uint) error {
	key := fmt.Sprintf("user:%d", userID)
	return redis.Del(key)
}
