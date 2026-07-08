package handler

import (
	"flower-shop-backend/internal/service"
	"flower-shop-backend/internal/model"
	"flower-shop-backend/pkg/util"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{
		productService: service.NewProductService(),
	}
}

// GetCategories 获取分类列表
// @Summary 获取分类列表
// @Tags 商品分类
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/products/categories [get]
func (h *ProductHandler) GetCategories(c *gin.Context) {
	categories, err := h.productService.GetCategories()
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, categories)
}

// GetProduct 获取商品详情
// @Summary 获取商品详情
// @Tags 商品
// @Param id path int true "商品 ID"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/products/:id [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	product, err := h.productService.GetProduct(uint(id))
	if err != nil {
		util.Error(c, 404, "商品不存在")
		return
	}

	util.Success(c, product)
}

// GetProducts 获取商品列表
// @Summary 获取商品列表
// @Tags 商品
// @Param categoryId query int false "分类 ID"
// @Param keyword query string false "搜索关键词"
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/products [get]
func (h *ProductHandler) GetProducts(c *gin.Context) {
	categoryIDStr := c.Query("categoryId")
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	var categoryID *uint
	if categoryIDStr != "" {
		id, _ := strconv.ParseUint(categoryIDStr, 10, 32)
		categoryID = new(uint)
		*categoryID = uint(id)
	}

	products, total, err := h.productService.GetProducts(&service.ProductQuery{
		Keyword:    keyword,
		CategoryID: categoryID,
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Paginate(c, products, int(total), page, pageSize)
}

// GetHotProducts 获取热销商品
// @Summary 获取热销商品
// @Tags 商品
// @Param limit query int false "数量限制"
// @Produce json
// @Success 200 {object} util.Response
// @Router /api/v1/products/hot [get]
func (h *ProductHandler) GetHotProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	products, err := h.productService.GetHotProducts(limit)
	if err != nil {
		util.Error(c, 500, "获取失败")
		return
	}

	util.Success(c, products)
}

// CreateProduct 创建商品 (管理员)
// @Summary 创建商品
// @Tags 商品管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param data body model.Product true "商品信息"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	if err := h.productService.CreateProduct(&product); err != nil {
		util.Error(c, 500, "创建失败")
		return
	}

	util.SuccessWithMsg(c, "创建成功", product)
}

// UpdateProduct 更新商品 (管理员)
// @Summary 更新商品
// @Tags 商品管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "商品 ID"
// @Param data body model.Product true "商品信息"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/products/:id [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}
	product.ID = uint(id)

	if err := h.productService.UpdateProduct(&product); err != nil {
		util.Error(c, 500, "更新失败")
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

// DeleteProduct 删除商品 (管理员)
// @Summary 删除商品
// @Tags 商品管理
// @Security ApiKeyAuth
// @Param id path int true "商品 ID"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/products/:id [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	if err := h.productService.DeleteProduct(uint(id)); err != nil {
		util.Error(c, 500, "删除失败")
		return
	}

	util.SuccessWithMsg(c, "删除成功", nil)
}

// ToggleProductStatus 上下架商品 (管理员)
// @Summary 上下架商品
// @Tags 商品管理
// @Security ApiKeyAuth
// @Param id path int true "商品 ID"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/products/:id/toggle [post]
func (h *ProductHandler) ToggleProductStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	if err := h.productService.ToggleStatus(uint(id)); err != nil {
		util.Error(c, 500, "操作失败")
		return
	}

	util.SuccessWithMsg(c, "操作成功", nil)
}

// CreateCategory 创建分类 (管理员)
// @Summary 创建分类
// @Tags 商品分类管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param data body model.Category true "分类信息"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/categories [post]
func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}

	if err := h.productService.CreateCategory(&category); err != nil {
		util.Error(c, 500, "创建失败")
		return
	}

	util.SuccessWithMsg(c, "创建成功", category)
}

// UpdateCategory 更新分类 (管理员)
// @Summary 更新分类
// @Tags 商品分类管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "分类 ID"
// @Param data body model.Category true "分类信息"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/categories/:id [put]
func (h *ProductHandler) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		util.Error(c, 400, "参数错误")
		return
	}
	category.ID = uint(id)

	if err := h.productService.UpdateCategory(&category); err != nil {
		util.Error(c, 500, "更新失败")
		return
	}

	util.SuccessWithMsg(c, "更新成功", nil)
}

// DeleteCategory 删除分类 (管理员)
// @Summary 删除分类
// @Tags 商品分类管理
// @Security ApiKeyAuth
// @Param id path int true "分类 ID"
// @Success 200 {object} util.Response
// @Router /api/v1/admin/categories/:id [delete]
func (h *ProductHandler) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)

	if err := h.productService.DeleteCategory(uint(id)); err != nil {
		util.Error(c, 500, "删除失败")
		return
	}

	util.SuccessWithMsg(c, "删除成功", nil)
}
