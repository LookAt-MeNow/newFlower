package handler

import (
	"flower-shop-backend/internal/service"
	"flower-shop-backend/pkg/util"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler() *OrderHandler {
	return &OrderHandler{
		orderService: service.NewOrderService(),
	}
}

// CreateOrder 创建订单
// @Summary 创建订单
// @Tags 订单
// @Accept json
// @Produce json
// @Param data body service.CreateOrderReq true "订单信息"
// @Success 200 {object} util.Response
// @Router /api/v1/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	var req service.CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	order, err := h.orderService.CreateOrder(id, &req)
	if err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.Success(c, order)
}

// GetOrder 获取订单详情
// @Summary 获取订单详情
// @Tags 订单
// @Param id path int true "订单 ID"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/orders/:id [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	order, err := h.orderService.GetOrder(uid, uint(id))
	if err != nil {
		util.Error(c, 404, "订单不存在")
		return
	}

	util.Success(c, order)
}

// GetUserOrders 获取用户订单列表
// @Summary 获取用户订单列表
// @Tags 订单
// @Param status query int false "订单状态"
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/orders [get]
func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	statusStr := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	var status *int
	if statusStr != "" {
		s, _ := strconv.Atoi(statusStr)
		status = &s
	}

	orders, total, err := h.orderService.GetUserOrders(id, page, pageSize, status)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Paginate(c, orders, int(total), page, pageSize)
}

// PayOrder 支付订单
// @Summary 支付订单
// @Tags 订单
// @Param orderNo path string true "订单号"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/orders/:orderNo/pay [post]
func (h *OrderHandler) PayOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	orderNo := c.Param("orderNo")

	payParams, err := h.orderService.PayOrder(id, orderNo)
	if err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.Success(c, payParams)
}

// WechatPayNotify 微信支付回调
// @Summary 微信支付回调
// @Tags 支付
// @Accept xml
// @Produce xml
// @Router /api/v1/payment/wechat/notify [post]
func (h *OrderHandler) WechatPayNotify(c *gin.Context) {
	// 简化处理，实际应该解析 XML 并验证签名
	orderNo := c.PostForm("out_trade_no")
	tradeNo := c.PostForm("transaction_id")

	if err := h.orderService.HandlePayNotify(orderNo, tradeNo); err != nil {
		c.XML(200, gin.H{"return_code": "FAIL", "return_msg": "失败"})
		return
	}

	c.XML(200, gin.H{"return_code": "SUCCESS", "return_msg": "成功"})
}

// CancelOrder 取消订单
// @Summary 取消订单
// @Tags 订单
// @Accept json
// @Produce json
// @Param orderNo path string true "订单号"
// @Param data body map[string]interface{} true "取消原因"
// @Success 200 {object} util.Response
// @Router /api/v1/orders/:orderNo/cancel [post]
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	orderNo := c.Param("orderNo")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}
	reason, _ := req["reason"].(string)

	if err := h.orderService.CancelOrder(id, orderNo, reason); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "取消成功", nil)
}

// ConfirmReceive 确认收货
// @Summary 确认收货
// @Tags 订单
// @Param orderNo path string true "订单号"
// @Success 200 {object} util.Response
// @Router /api/v1/orders/:orderNo/confirm [post]
func (h *OrderHandler) ConfirmReceive(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	orderNo := c.Param("orderNo")

	if err := h.orderService.ConfirmReceive(id, orderNo); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "确认成功", nil)
}

// GetAllOrders 获取所有订单 (管理员)
// @Summary 获取所有订单
// @Tags 订单管理
// @Security ApiKeyAuth
// @Param status query int false "订单状态"
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/admin/orders [get]
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	statusStr := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	var status *int
	if statusStr != "" {
		s, _ := strconv.Atoi(statusStr)
		status = &s
	}

	orders, total, err := h.orderService.GetAllOrders(page, pageSize, status)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Paginate(c, orders, int(total), page, pageSize)
}

// ShipOrder 发货 (管理员)
// @Summary 发货
// @Tags 订单管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderNo path string true "订单号"
// @Param data body map[string]interface{} true "物流信息"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/orders/:orderNo/ship [post]
func (h *OrderHandler) ShipOrder(c *gin.Context) {
	orderNo := c.Param("orderNo")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	expressCompany, _ := req["expressCompany"].(string)
	expressNo, _ := req["expressNo"].(string)

	if err := h.orderService.ShipOrder(orderNo, expressCompany, expressNo); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "发货成功", nil)
}

// GetOrderStats 获取订单统计 (管理员)
// @Summary 获取订单统计
// @Tags 数据统计
// @Security ApiKeyAuth
// @Param startTime query string false "开始时间"
// @Param endTime query string false "结束时间"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/admin/stats/orders [get]
func (h *OrderHandler) GetOrderStats(c *gin.Context) {
	startTimeStr := c.Query("startTime")
	endTimeStr := c.Query("endTime")

	startTime, _ := time.Parse("2006-01-02", startTimeStr)
	endTime, _ := time.Parse("2006-01-02", endTimeStr)

	totalOrders, totalAmount, err := h.orderService.GetOrderStats(startTime, endTime)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, gin.H{
		"totalOrders": totalOrders,
		"totalAmount": totalAmount,
	})
}
