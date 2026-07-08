package main

import (
	"flower-shop-backend/configs"
	"flower-shop-backend/internal/router"
	"flower-shop-backend/pkg/database"
	"flower-shop-backend/pkg/redis"
	"flower-shop-backend/pkg/util"
	"fmt"
	"log"
)

func main() {
	// 初始化配置
	if err := configs.InitConfig(); err != nil {
		log.Fatalf("初始化配置失败：%v", err)
	}

	// 初始化日志
	if err := util.InitLogger(); err != nil {
		log.Fatalf("初始化日志失败：%v", err)
	}

	// 初始化数据库
	if err := database.InitDB(); err != nil {
		log.Fatalf("初始化数据库失败：%v", err)
	}
	defer database.CloseDB()

	// 初始化 Redis
	if err := redis.InitRedis(); err != nil {
		log.Printf("警告：Redis 连接失败：%v", err)
	} else {
		defer redis.CloseRedis()
	}

	// 设置路由
	r := router.SetupRouter()

	// 启动服务器
	port := configs.AppConfig.Server.Port
	addr := fmt.Sprintf(":%d", port)
	
	util.Log.Info("服务器启动在端口 " + fmt.Sprintf("%d", port))
	if err := r.Run(addr); err != nil {
		log.Fatalf("启动服务器失败：%v", err)
	}
}
