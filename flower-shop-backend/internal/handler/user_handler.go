package handler

import (
	"flower-shop-backend/internal/service"
	"flower-shop-backend/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// Login 微信登录
// @Summary 微信登录
// @Tags 用户
// @Accept json
// @Produce json
// @Param data body service.LoginReq true "登录参数"
// @Success 200 {object} util.Response
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误："+err.Error())
		return
	}

	token, user, err := h.userService.WechatLogin(&req)
	if err != nil {
		util.Error(c, 401, err.Error())
		return
	}

	util.Success(c, gin.H{
		"token": token,
		"user":  user,
	})
}

// Register 微信注册
// @Summary 微信注册
// @Tags 用户
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "注册参数"
// @Success 200 {object} util.Response
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	code, _ := req["code"].(string)
	nickname, _ := req["nickname"].(string)
	avatar, _ := req["avatar"].(string)
	phone, _ := req["phone"].(string)
	verifyCode, _ := req["verifyCode"].(string)

	token, user, err := h.userService.WechatRegister(code, nickname, avatar, phone, verifyCode)
	if err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.Success(c, gin.H{
		"token": token,
		"user":  user,
	})
}

// GetProfile 获取用户信息
// @Summary 获取用户信息
// @Tags 用户
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	user, err := h.userService.GetProfile(id)
	if err != nil {
		util.Error(c, 404, "用户不存在")
		return
	}

	util.Success(c, user)
}

// UpdateProfile 更新用户信息
// @Summary 更新用户信息
// @Tags 用户
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "用户信息"
// @Success 200 {object} util.Response
// @Router /api/v1/user/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	nickname, _ := req["nickname"].(string)
	avatar, _ := req["avatar"].(string)

	var gender int
	if g, ok := req["gender"].(float64); ok {
		gender = int(g)
	}
	birthday, _ := req["birthday"].(string)

	if err := h.userService.UpdateProfile(id, nickname, avatar, gender, birthday); err != nil {
		util.Error(c, 500, "更新失败")
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

// BindPhone 绑定手机号
// @Summary 绑定手机号
// @Tags 用户
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "手机号和验证码"
// @Success 200 {object} util.Response
// @Router /api/v1/user/bind-phone [post]
func (h *UserHandler) BindPhone(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	phone, _ := req["phone"].(string)
	code, _ := req["code"].(string)

	if err := h.userService.BindPhone(id, phone, code); err != nil {
		util.Error(c, 400, err.Error())
		return
	}

	util.SuccessWithMsg(c, "绑定成功", nil)
}

// GetAddresses 获取收货地址列表
// @Summary 获取收货地址列表
// @Tags 收货地址
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/user/addresses [get]
func (h *UserHandler) GetAddresses(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	addresses, err := h.userService.GetAddresses(id)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, addresses)
}

// CreateAddress 创建收货地址
// @Summary 创建收货地址
// @Tags 收货地址
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "地址信息"
// @Success 200 {object} util.Response
// @Router /api/v1/user/addresses [post]
func (h *UserHandler) CreateAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := userID.(uint)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	contactName, _ := req["contactName"].(string)
	phone, _ := req["phone"].(string)
	province, _ := req["province"].(string)
	city, _ := req["city"].(string)
	district, _ := req["district"].(string)
	detail, _ := req["detail"].(string)

	var isDefault int
	if d, ok := req["isDefault"].(float64); ok {
		isDefault = int(d)
	}

	if err := h.userService.CreateAddress(id, contactName, phone, province, city, district, detail, isDefault); err != nil {
		util.Error(c, 500, "创建失败")
		return
	}

	util.SuccessWithMsg(c, "创建成功", nil)
}

// UpdateAddress 更新收货地址
// @Summary 更新收货地址
// @Tags 收货地址
// @Accept json
// @Produce json
// @Param id path int true "地址 ID"
// @Param data body map[string]interface{} true "地址信息"
// @Success 200 {object} util.Response
// @Router /api/v1/user/addresses/:id [put]
func (h *UserHandler) UpdateAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	contactName, _ := req["contactName"].(string)
	phone, _ := req["phone"].(string)
	province, _ := req["province"].(string)
	city, _ := req["city"].(string)
	district, _ := req["district"].(string)
	detail, _ := req["detail"].(string)

	var isDefault int
	if d, ok := req["isDefault"].(float64); ok {
		isDefault = int(d)
	}

	if err := h.userService.UpdateAddress(uid, uint(id), contactName, phone, province, city, district, detail, isDefault); err != nil {
		util.Error(c, 500, "更新失败")
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

// DeleteAddress 删除收货地址
// @Summary 删除收货地址
// @Tags 收货地址
// @Param id path int true "地址 ID"
// @Success 200 {object} util.Response
// @Router /api/v1/user/addresses/:id [delete]
func (h *UserHandler) DeleteAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(uint)

	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	if err := h.userService.DeleteAddress(uid, uint(id)); err != nil {
		util.Error(c, 500, "删除失败")
		return
	}

	util.SuccessWithMsg(c, "删除成功", nil)
}
