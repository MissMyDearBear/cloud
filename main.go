package main

import (
	"log"
	"service/internal/handler"
	"service/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 1. 初始化数据库
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 2. 自动迁移 (创建表)
	db.AutoMigrate(&model.User{})

	// 3. 初始化 Handler (注入 DB)
	authHandler := handler.NewAuthHandler(db)

	// 4. 设置路由
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
	}

	// 5. 启动服务
	r.Run(":9999")
}