package repository

import (
	"encoding/json"
	"errors"
	"flower-shop-backend/internal/model"
	"flower-shop-backend/pkg/database"
	"flower-shop-backend/pkg/redis"
	"fmt"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) Create(product *model.Product) error {
	return database.DB.Create(product).Error
}

func (r *ProductRepository) FindByID(id uint) (*model.Product, error) {
	// 先查缓存
	cacheKey := fmt.Sprintf("product:%d", id)
	if data, err := redis.Get(cacheKey); err == nil {
		var product model.Product
		if err := json.Unmarshal([]byte(data), &product); err == nil {
			return &product, nil
		}
	}

	var product model.Product
	err := database.DB.Preload("Category").Preload("ProductImages").First(&product, id).Error
	if err != nil {
		return nil, err
	}

	// 写入缓存
	r.SetProductCache(&product)
	return &product, nil
}

func (r *ProductRepository) FindByCategory(categoryID uint, page, pageSize int) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := database.DB.Model(&model.Product{}).Where("category_id = ? AND status = 1", categoryID)
	query.Count(&total)
	err := query.Preload("Category").Order("sort DESC, created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&products).Error
	return products, total, err
}

func (r *ProductRepository) FindAll(page, pageSize int) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := database.DB.Model(&model.Product{}).Where("status = 1")
	query.Count(&total)
	err := query.Preload("Category").Order("sort DESC, sales DESC, created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&products).Error
	return products, total, err
}

func (r *ProductRepository) Search(keyword string, categoryID *uint, page, pageSize int) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := database.DB.Model(&model.Product{}).Where("status = 1")
	if categoryID != nil && *categoryID > 0 {
		query = query.Where("category_id = ?", *categoryID)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	query.Count(&total)
	err := query.Preload("Category").Order("sort DESC, sales DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&products).Error
	return products, total, err
}

func (r *ProductRepository) Update(product *model.Product) error {
	err := database.DB.Save(product).Error
	if err == nil {
		r.SetProductCache(product)
	}
	return err
}

func (r *ProductRepository) Delete(id uint) error {
	err := database.DB.Delete(&model.Product{}, id).Error
	if err == nil {
		redis.Del(fmt.Sprintf("product:%d", id))
	}
	return err
}

func (r *ProductRepository) UpdateStock(id uint, stock int) error {
	err := database.DB.Model(&model.Product{}).Where("id = ?", id).Update("stock", stock).Error
	if err == nil {
		redis.Del(fmt.Sprintf("product:%d", id))
	}
	return err
}

func (r *ProductRepository) DecreaseStock(id uint, quantity int) error {
	return database.DB.Model(&model.Product{}).Where("id = ? AND stock >= ?", id, quantity).Update("stock", database.DB.Raw("stock - ?", quantity)).Error
}

func (r *ProductRepository) IncreaseStock(id uint, quantity int) error {
	return database.DB.Model(&model.Product{}).Where("id = ?", id).Update("stock", database.DB.Raw("stock + ?", quantity)).Error
}

func (r *ProductRepository) FindCategories() ([]model.Category, error) {
	// 先查缓存
	if data, err := redis.Get("categories"); err == nil {
		var categories []model.Category
		if err := json.Unmarshal([]byte(data), &categories); err == nil {
			return categories, nil
		}
	}

	var categories []model.Category
	err := database.DB.Where("status = 1 AND parent_id = 0").Order("sort ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}

	// 查询子分类
	for i := range categories {
		database.DB.Where("parent_id = ? AND status = 1", categories[i].ID).Order("sort ASC").Find(&categories[i].Children)
	}

	// 写入缓存
	redis.Set("categories", categories, 3600)
	return categories, nil
}

func (r *ProductRepository) CreateCategory(category *model.Category) error {
	return database.DB.Create(category).Error
}

func (r *ProductRepository) UpdateCategory(category *model.Category) error {
	err := database.DB.Save(category).Error
	if err == nil {
		redis.Del("categories")
	}
	return err
}

func (r *ProductRepository) DeleteCategory(id uint) error {
	err := database.DB.Delete(&model.Category{}, id).Error
	if err == nil {
		redis.Del("categories")
	}
	return err
}

func (r *ProductRepository) SetProductCache(product *model.Product) error {
	key := fmt.Sprintf("product:%d", product.ID)
	data, _ := json.Marshal(product)
	return redis.Set(key, string(data), 3600)
}

func (r *ProductRepository) GetProductListCache() ([]model.Product, error) {
	if data, err := redis.Get("products:list"); err == nil {
		var products []model.Product
		if err := json.Unmarshal([]byte(data), &products); err == nil {
			return products, nil
		}
	}
	return nil, errors.New("cache not found")
}

func (r *ProductRepository) SetProductListCache(products []model.Product) error {
	data, _ := json.Marshal(products)
	return redis.Set("products:list", string(data), 1800)
}
