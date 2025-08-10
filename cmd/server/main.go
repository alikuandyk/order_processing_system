package main

import (
	"log"
	"order_processing_system/internal/handlers"
	"order_processing_system/internal/storage"

	"github.com/gin-gonic/gin"
	"go.temporal.io/sdk/client"
	"go.uber.org/zap"
)

func main() {
	// Инициализируем логгер
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Не удалось инициализировать логгер:", err)
	}
	defer logger.Sync()

	logger.Info("Запускаем веб-сервер")

	// Создаем Temporal клиент
	temporalClient, err := client.Dial(client.Options{
		HostPort: "localhost:7233", // Адрес Temporal сервера по умолчанию
	})
	if err != nil {
		logger.Fatal("Не удалось создать Temporal клиент", zap.Error(err))
	}
	defer temporalClient.Close()

	// Инициализируем хранилище
	storage := storage.NewMemoryStorage()

	// Инициализируем обработчики
	orderHandler := handlers.NewOrderHandler(temporalClient, storage, logger)

	// Инициализируем Gin роутер
	router := gin.Default()

	// Статические файлы
	router.Static("/static", "./web/static")
	router.LoadHTMLGlob("web/static/*.html")

	// Корневой маршрут для веб-интерфейса
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	// API маршруты
	api := router.Group("/api/v1")
	{
		// Маршруты для заказов
		api.POST("/orders", orderHandler.CreateOrder)
		api.GET("/orders", orderHandler.GetAllOrders)
		api.GET("/orders/:id", orderHandler.GetOrder)

		// Маршруты для workflow
		api.GET("/workflows/:workflow_id/status", orderHandler.GetWorkflowStatus)
		api.POST("/workflows/:workflow_id/cancel", orderHandler.CancelOrder)
	}

	logger.Info("Запускаем сервер на порту 8080")
	logger.Info("Веб-интерфейс доступен по адресу: http://localhost:8080")
	logger.Info("API эндпоинты:")
	logger.Info("  POST /api/v1/orders - Создать новый заказ")
	logger.Info("  GET  /api/v1/orders - Получить все заказы")
	logger.Info("  GET  /api/v1/orders/:id - Получить заказ по ID")
	logger.Info("  GET  /api/v1/workflows/:workflow_id/status - Получить статус workflow")
	logger.Info("  POST /api/v1/workflows/:workflow_id/cancel - Отменить workflow")

	if err := router.Run(":8080"); err != nil {
		logger.Fatal("Не удалось запустить сервер", zap.Error(err))
	}
}
