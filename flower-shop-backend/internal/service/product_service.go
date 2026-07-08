package service

import (
	"flower-shop-backend/internal/model"
	"flower-shop-backend/internal/repository"
	"errors"
)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService() *ProductService {
	return &ProductService{
		productRepo: repository.NewProductRepository(),
	}
}

type ProductQuery struct {
	Keyword    string
	CategoryID *uint
	Page       int
	PageSize   int
}

func (s *ProductService) GetProduct(id uint) (*model.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *ProductService) GetProducts(query *ProductQuery) ([]model.Product, int64, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	if query.CategoryID != nil && *query.CategoryID > 0 {
		return s.productRepo.FindByCategory(*query.CategoryID, query.Page, query.PageSize)
	}

	return s.productRepo.Search(query.Keyword, query.CategoryID, query.Page, query.PageSize)
}

func (s *ProductService) GetAllProducts(page, pageSize int) ([]model.Product, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	return s.productRepo.FindAll(page, pageSize)
}

func (s *ProductService) CreateProduct(product *model.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("invalid price")
	}
	return s.productRepo.Create(product)
}

func (s *ProductService) UpdateProduct(product *model.Product) error {
	exist, err := s.productRepo.FindByID(product.ID)
	if err != nil {
		return errors.New("product not found")
	}

	if product.Name != "" {
		exist.Name = product.Name
	}
	if product.Price > 0 {
		exist.Price = product.Price
	}
	if product.Stock >= 0 {
		exist.Stock = product.Stock
	}
	if product.Status >= 0 {
		exist.Status = product.Status
	}
	if product.CategoryID > 0 {
		exist.CategoryID = product.CategoryID
	}

	return s.productRepo.Update(exist)
}

func (s *ProductService) DeleteProduct(id uint) error {
	_, err := s.productRepo.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}
	return s.productRepo.Delete(id)
}

func (s *ProductService) UpdateStock(id uint, stock int) error {
	return s.productRepo.UpdateStock(id, stock)
}

func (s *ProductService) ToggleStatus(id uint) error {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}

	product.Status = 1 - product.Status
	return s.productRepo.Update(product)
}

func (s *ProductService) GetCategories() ([]model.Category, error) {
	return s.productRepo.FindCategories()
}

func (s *ProductService) CreateCategory(category *model.Category) error {
	if category.Name == "" {
		return errors.New("category name is required")
	}
	return s.productRepo.CreateCategory(category)
}

func (s *ProductService) UpdateCategory(category *model.Category) error {
	return s.productRepo.UpdateCategory(category)
}

func (s *ProductService) DeleteCategory(id uint) error {
	// 检查是否有商品使用该分类
	// 简化处理，直接删除
	return s.productRepo.DeleteCategory(id)
}

func (s *ProductService) GetHotProducts(limit int) ([]model.Product, error) {
	return s.productRepo.GetHotProducts(limit)
}
