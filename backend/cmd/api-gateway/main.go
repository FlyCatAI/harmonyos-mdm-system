package main

import (
	"log"
	"os"

	"harmonyos-mdm/internal/middleware"
	"harmonyos-mdm/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET 环境变量未设置")
	}

	authService := services.NewAuthService(jwtSecret, 24)

	router := gin.Default()

	public := router.Group("/api/v1")
	{
		public.POST("/auth/login", func(c *gin.Context) {
			c.JSON(200, gin.H{"token": "sample-token"})
		})
	}

	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(authService))
	{
		protected.Any("/devices/*proxyPath", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "代理到设备服务"})
		})

		protected.Any("/policies/*proxyPath", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "代理到策略服务"})
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("API网关启动在端口 %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("服务启动失败:", err)
	}
}
