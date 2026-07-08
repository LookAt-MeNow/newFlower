package router

import (
	"flower-shop-backend/internal/handler"
	"flower-shop-backend/internal/middleware"
	"flower-shop-backend/pkg/util"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		util.Success(c, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 认证相关 (无需登录)
		auth := v1.Group("/auth")
		{
			auth.POST("/login", handler.NewUserHandler().Login)
			auth.POST("/register", handler.NewUserHandler().Register)
		}

		// 需要登录的用户接口
		user := v1.Group("")
		user.Use(middleware.JWTAuth())
		{
			// 用户信息
			user.GET("/user/profile", handler.NewUserHandler().GetProfile)
			user.PUT("/user/profile", handler.NewUserHandler().UpdateProfile)
			user.POST("/user/bind-phone", handler.NewUserHandler().BindPhone)

			// 收货地址
			user.GET("/user/addresses", handler.NewUserHandler().GetAddresses)
			user.POST("/user/addresses", handler.NewUserHandler().CreateAddress)
			user.PUT("/user/addresses/:id", handler.NewUserHandler().UpdateAddress)
			user.DELETE("/user/addresses/:id", handler.NewUserHandler().DeleteAddress)

			// 商品浏览
			user.GET("/products", handler.NewProductHandler().GetProducts)
			user.GET("/products/categories", handler.NewProductHandler().GetCategories)
			user.GET("/products/:id", handler.NewProductHandler().GetProduct)
			user.GET("/products/hot", handler.NewProductHandler().GetHotProducts)

			// 购物车
			user.GET("/cart", handler.NewCartHandler().GetCart)
			user.GET("/cart/count", handler.NewCartHandler().GetCartCount)
			user.POST("/cart", handler.NewCartHandler().AddToCart)
			user.PUT("/cart/quantity", handler.NewCartHandler().UpdateCartQuantity)
			user.DELETE("/cart/:productId", handler.NewCartHandler().RemoveFromCart)
			user.POST("/cart/clear", handler.NewCartHandler().ClearCart)

			// 订单
			user.POST("/orders", handler.NewOrderHandler().CreateOrder)
			user.GET("/orders", handler.NewOrderHandler().GetUserOrders)
			user.GET("/orders/:id", handler.NewOrderHandler().GetOrder)
			user.POST("/orders/:orderNo/pay", handler.NewOrderHandler().PayOrder)
			user.POST("/orders/:orderNo/cancel", handler.NewOrderHandler().CancelOrder)
			user.POST("/orders/:orderNo/confirm", handler.NewOrderHandler().ConfirmReceive)

			// 支付回调
			v1.POST("/payment/wechat/notify", handler.NewOrderHandler().WechatPayNotify)
		}

		// 管理员接口
		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth(), middleware.AdminAuth())
		{
			// 商品管理
			admin.GET("/products", handler.NewProductHandler().GetProducts)
			admin.POST("/products", handler.NewProductHandler().CreateProduct)
			admin.PUT("/products/:id", handler.NewProductHandler().UpdateProduct)
			admin.DELETE("/products/:id", handler.NewProductHandler().DeleteProduct)
			admin.POST("/products/:id/toggle", handler.NewProductHandler().ToggleProductStatus)

			// 分类管理
			admin.GET("/categories", handler.NewProductHandler().GetCategories)
			admin.POST("/categories", handler.NewProductHandler().CreateCategory)
			admin.PUT("/categories/:id", handler.NewProductHandler().UpdateCategory)
			admin.DELETE("/categories/:id", handler.NewProductHandler().DeleteCategory)

			// 订单管理
			admin.GET("/orders", handler.NewOrderHandler().GetAllOrders)
			admin.POST("/orders/:orderNo/ship", handler.NewOrderHandler().ShipOrder)

			// 数据统计
			admin.GET("/stats/orders", handler.NewOrderHandler().GetOrderStats)
		}
	}

	return r
}
