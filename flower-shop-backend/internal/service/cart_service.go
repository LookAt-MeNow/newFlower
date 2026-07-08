package service

import (
	"flower-shop-backend/internal/model"
	"flower-shop-backend/internal/repository"
	"errors"
)

type CartService struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartService() *CartService {
	return &CartService{
		cartRepo:    repository.NewCartRepository(),
		productRepo: repository.NewProductRepository(),
	}
}

func (s *CartService) GetCart(userID uint) ([]model.CartItem, error) {
	carts, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	items := make([]model.CartItem, 0, len(carts))
	for _, cart := range carts {
		items = append(items, model.CartItem{
			ID:          cart.ID,
			ProductID:   cart.ProductID,
			ProductName: cart.Product.Name,
			Image:       cart.Product.Image,
			Price:       cart.Product.Price,
			Quantity:    cart.Quantity,
			Stock:       cart.Product.Stock,
			Sales:       cart.Product.Sales,
		})
	}

	return items, nil
}

func (s *CartService) AddToCart(userID, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	if product.Status != 1 {
		return errors.New("product is not available")
	}

	if product.Stock < quantity {
		return errors.New("insufficient stock")
	}

	return s.cartRepo.AddOrUpdate(userID, productID, quantity)
}

func (s *CartService) UpdateQuantity(userID, productID uint, quantity int) error {
	if quantity <= 0 {
		return s.RemoveFromCart(userID, productID)
	}

	cart, err := s.cartRepo.FindByProductID(userID, productID)
	if err != nil {
		return errors.New("cart item not found")
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	if product.Stock < quantity {
		return errors.New("insufficient stock")
	}

	cart.Quantity = quantity
	return s.cartRepo.Update(cart)
}

func (s *CartService) RemoveFromCart(userID, productID uint) error {
	return s.cartRepo.Delete(userID, productID)
}

func (s *CartService) RemoveCartItems(userID uint, productIDs []uint) error {
	for _, productID := range productIDs {
		if err := s.cartRepo.Delete(userID, productID); err != nil {
			return err
		}
	}
	return nil
}

func (s *CartService) ClearCart(userID uint) error {
	carts, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	for _, cart := range carts {
		if err := s.cartRepo.DeleteByID(cart.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *CartService) GetCartCount(userID uint) (int64, error) {
	return s.cartRepo.GetCartCount(userID)
}

func (s *CartService) ValidateCartItems(userID uint, items []struct {
	ProductID uint `json:"productId"`
	Quantity  int  `json:"quantity"`
}) (float64, error) {
	totalAmount := 0.0
	for _, item := range items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return 0, errors.New("product not found: " + string(rune(item.ProductID)))
		}

		if product.Status != 1 {
			return 0, errors.New("product is not available: " + string(rune(item.ProductID)))
		}

		if product.Stock < item.Quantity {
			return 0, errors.New("insufficient stock for product: " + string(rune(item.ProductID)))
		}

		totalAmount += product.Price * float64(item.Quantity)
	}

	return totalAmount, nil
}
