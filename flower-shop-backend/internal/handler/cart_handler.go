package handler

import (
	"flower-shop-backend/internal/service"
	"flower-shop-backend/pkg/util"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartService *service.CartService
}

func NewCartHandler() *CartHandler {
	return &CartHandler{
		cartService: service.NewCartService(),
	}
}

// GetCart 获取购物车
// @Summary 获取购物车
// @Tags 购物车
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/cart [get]
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	items, err := h.cartService.GetCart(id)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, items)
}

// GetCartCount 获取购物车商品数量
// @Summary 获取购物车商品数量
// @Tags 购物车
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/cart/count [get]
func (h *CartHandler) GetCartCount(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	count, err := h.cartService.GetCartCount(id)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, gin.H{"count": count})
}

// AddToCart 添加到购物车
// @Summary 添加到购物车
// @Tags 购物车
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "商品信息"
// @Success 200 {object} util.Response
// @Router /api/v1/cart [post]
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	productID, _ := strconv.ParseUint(fmt.Sprintf("%v", req["productId"]), 10, 32)
	quantity, _ := strconv.Atoi(fmt.Sprintf("%v", req["quantity"]))

	if err := h.cartService.AddToCart(id, uint(productID), quantity); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "添加成功", nil)
}

// UpdateCartQuantity 更新购物车商品数量
// @Summary 更新购物车商品数量
// @Tags 购物车
// @Accept json
// @Produce json
// @Param productId query int true "商品 ID"
// @Param data body map[string]interface{} true "数量"
// @Success 200 {object} util.Response
// @Router /api/v1/cart/quantity [put]
func (h *CartHandler) UpdateCartQuantity(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	productIDStr := c.Query("productId")
	productID, _ := strconv.ParseUint(productIDStr, 10, 32)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	quantity, _ := strconv.Atoi(fmt.Sprintf("%v", req["quantity"]))

	if err := h.cartService.UpdateQuantity(uid, uint(productID), quantity); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

// RemoveFromCart 移除购物车商品
// @Summary 移除购物车商品
// @Tags 购物车
// @Param productId path int true "商品 ID"
// @Success 200 {object} util.Response
// @Router /api/v1/cart/:productId [delete]
func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	productIDStr := c.Param("productId")
	productID, _ := strconv.ParseUint(productIDStr, 10, 32)

	if err := h.cartService.RemoveFromCart(uid, uint(productID)); err != nil {
		util.Error(c, 500, "移除失败")
		return
	}

	util.SuccessWithMsg(c, "移除成功", nil)
}

// ClearCart 清空购物车
// @Summary 清空购物车
// @Tags 购物车
// @Success 200 {object} util.Response
// @Router /api/v1/cart/clear [post]
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	if err := h.cartService.ClearCart(id); err != nil {
		util.Error(c, 500, "清空失败")
		return
	}

	util.SuccessWithMsg(c, "清空成功", nil)
}
