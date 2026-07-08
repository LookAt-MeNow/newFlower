package service

import (
	"errors"
	"flower-shop-backend/internal/model"
	"flower-shop-backend/internal/repository"
	"flower-shop-backend/pkg/database"
	"flower-shop-backend/pkg/wechat"
	"fmt"
	"time"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
	userRepo    *repository.UserRepository
	wechatPay   *wechat.WechatPayment
}

func NewOrderService() *OrderService {
	return &OrderService{
		orderRepo:   repository.NewOrderRepository(),
		cartRepo:    repository.NewCartRepository(),
		productRepo: repository.NewProductRepository(),
		userRepo:    repository.NewUserRepository(),
		wechatPay:   wechat.NewWechatPayment(),
	}
}

type CreateOrderReq struct {
	AddressID    uint `json:"addressId"`
	ProductItems []struct {
		ProductID uint `json:"productId"`
		Quantity  int  `json:"quantity"`
	} `json:"productItems"`
	Postscript  string  `json:"postscript"`
	TotalAmount float64 `json:"totalAmount"`
}

func (s *OrderService) CreateOrder(userID uint, req *CreateOrderReq) (*model.Order, error) {
	// 验证商品
	var orderItems []model.OrderItem
	var totalAmount float64

	for _, item := range req.ProductItems {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found")
		}

		if product.Status != 1 {
			return nil, errors.New("product is not available")
		}

		if product.Stock < item.Quantity {
			return nil, errors.New(fmt.Sprintf("insufficient stock for product %s", product.Name))
		}

		itemTotal := product.Price * float64(item.Quantity)
		totalAmount += itemTotal

		orderItems = append(orderItems, model.OrderItem{
			ProductID:   item.ProductID,
			ProductName: product.Name,
			Image:       product.Image,
			Price:       product.Price,
			Quantity:    item.Quantity,
			Total:       itemTotal,
		})
	}

	// 获取收货地址
	var address *model.Address
	if req.AddressID > 0 {
		address, _ = s.userRepo.FindAddressByID(req.AddressID, userID)
	}
	if address == nil {
		addresses, _ := s.userRepo.FindAddresses(userID)
		if len(addresses) > 0 {
			address = &addresses[0]
		}
	}
	if address == nil {
		return nil, errors.New("please add shipping address first")
	}

	// 生成订单号
	orderNo := fmt.Sprintf("%d%d", time.Now().UnixNano(), userID)

	// 创建订单
	order := &model.Order{
		OrderNo:         orderNo,
		UserID:          userID,
		TotalAmount:     totalAmount,
		DiscountAmount:  0,
		PayAmount:       totalAmount,
		PayType:         1,
		PayStatus:       0,
		Status:          0,
		ReceiverName:    address.ContactName,
		ReceiverPhone:   address.Phone,
		ReceiverAddress: fmt.Sprintf("%s%s%s%s", address.Province, address.City, address.District, address.Detail),
		Postscript:      req.Postscript,
	}

	// 开启事务
	tx := database.DB.Begin()

	// 创建订单
	if err := tx.Create(order).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 创建订单商品
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
	}
	if err := tx.Create(&orderItems).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 扣减库存
	for _, item := range req.ProductItems {
		if err := tx.Model(&model.Product{}).Where("id = ? AND stock >= ?", item.ProductID, item.Quantity).
			Update("stock", tx.Raw("stock - ?", item.Quantity)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		if err := tx.Model(&model.Product{}).Where("id = ?", item.ProductID).
			Update("sales", tx.Raw("sales + ?", item.Quantity)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	tx.Commit()

	// 创建订单状态记录
	s.orderRepo.CreateStatusHistory(&model.OrderStatusHistory{
		OrderID: order.ID,
		Status:  0,
		Remark:  "订单创建",
	})

	return order, nil
}

func (s *OrderService) GetOrder(userID uint, orderID uint) (*model.Order, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}

	if order.UserID != userID {
		return nil, errors.New("order not found")
	}

	return order, nil
}

func (s *OrderService) GetUserOrders(userID uint, page, pageSize int, status *int) ([]model.Order, int64, error) {
	return s.orderRepo.FindByUserID(userID, page, pageSize, status)
}

func (s *OrderService) PayOrder(userID uint, orderNo string) (map[string]interface{}, error) {
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.UserID != userID {
		return nil, errors.New("order not found")
	}

	if order.PayStatus == 1 {
		return nil, errors.New("order already paid")
	}

	if order.Status == 4 || order.Status == 5 {
		return nil, errors.New("order cannot be paid")
	}

	// 调用微信支付
	unifyReq := &wechat.UnifyOrderReq{
		Body:           fmt.Sprintf("花卉订单%s", orderNo),
		OutTradeNo:     orderNo,
		TotalFee:       int(order.PayAmount * 100), // 转换为分
		SpbillCreateIP: "127.0.0.1",
		OpenID:         order.User.OpenID,
	}

	resp, err := s.wechatPay.UnifyOrder(unifyReq)
	if err != nil {
		return nil, err
	}

	if resp.ReturnCode != "SUCCESS" || resp.ResultCode != "SUCCESS" {
		return nil, errors.New("wechat payment failed")
	}

	// 获取支付参数
	payParams, err := s.wechatPay.GetPayParams(resp.PrepayID, order.User.OpenID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"appId":     payParams.AppId,
		"timeStamp": payParams.TimeStamp,
		"nonceStr":  payParams.NonceStr,
		"package":   payParams.Package,
		"signType":  payParams.SignType,
		"paySign":   payParams.PaySign,
	}, nil
}

func (s *OrderService) HandlePayNotify(orderNo string, tradeNo string) error {
	payTime := time.Now()
	return s.orderRepo.UpdatePayStatus(orderNo, 1, tradeNo, &payTime)
}

func (s *OrderService) CancelOrder(userID uint, orderNo, reason string) error {
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		return errors.New("order not found")
	}

	if order.UserID != userID {
		return errors.New("order not found")
	}

	if order.Status != 0 {
		return errors.New("order cannot be cancelled")
	}

	cancelTime := time.Now()
	err = s.orderRepo.Cancel(orderNo, reason, &cancelTime)
	if err != nil {
		return err
	}

	// 恢复库存
	for _, item := range order.OrderItems {
		s.productRepo.IncreaseStock(item.ProductID, item.Quantity)
	}

	// 记录状态
	s.orderRepo.CreateStatusHistory(&model.OrderStatusHistory{
		OrderID: order.ID,
		Status:  4,
		Remark:  "用户取消订单：" + reason,
	})

	return nil
}

func (s *OrderService) ShipOrder(orderNo, expressCompany, expressNo string) error {
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		return errors.New("order not found")
	}

	if order.Status != 1 {
		return errors.New("order cannot be shipped")
	}

	shipTime := time.Now()
	return s.orderRepo.Ship(orderNo, expressCompany, expressNo, &shipTime)
}

func (s *OrderService) ConfirmReceive(userID uint, orderNo string) error {
	order, err := s.orderRepo.FindByOrderNo(orderNo)
	if err != nil {
		return errors.New("order not found")
	}

	if order.UserID != userID {
		return errors.New("order not found")
	}

	if order.Status != 2 {
		return errors.New("order cannot be confirmed")
	}

	finishTime := time.Now()
	err = s.orderRepo.Finish(orderNo, &finishTime)
	if err != nil {
		return err
	}

	s.orderRepo.CreateStatusHistory(&model.OrderStatusHistory{
		OrderID: order.ID,
		Status:  3,
		Remark:  "用户确认收货",
	})

	return nil
}

func (s *OrderService) GetAllOrders(page, pageSize int, status *int) ([]model.Order, int64, error) {
	return s.orderRepo.FindOrders(page, pageSize, status, nil, nil)
}

func (s *OrderService) GetOrderStats(startTime, endTime time.Time) (totalOrders int64, totalAmount float64, err error) {
	return s.orderRepo.GetOrderStats(startTime, endTime)
}
