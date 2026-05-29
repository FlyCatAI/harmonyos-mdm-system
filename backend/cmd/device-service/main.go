package main

import (
	"database/sql"
	"log"
	"os"

	"harmonyos-mdm/internal/handlers"
	"harmonyos-mdm/internal/repositories"
	"harmonyos-mdm/internal/services"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	connStr := "host=" + dbHost + " port=" + dbPort + " user=" + dbUser + " password=" + dbPassword + " dbname=" + dbName + " sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	defer db.Close()

	deviceRepo := repositories.NewDeviceRepository(db)
	deviceService := services.NewDeviceService(deviceRepo)
	deviceHandler := handlers.NewDeviceHandler(deviceService)

	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		deviceHandler.RegisterRoutes(v1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("设备服务启动在端口 %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("服务启动失败:", err)
	}
}
