package main

import (
	"log"
	"order_processing_system/internal/activities"
	"order_processing_system/internal/storage"
	"order_processing_system/internal/workflows"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.uber.org/zap"
)

func main() {
	// Инициализируем логгер
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Не удалось инициализировать логгер:", err)
	}
	defer logger.Sync()

	logger.Info("Запускаем Temporal worker")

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

	// Создаем worker
	w := worker.New(temporalClient, "order_processing_queue", worker.Options{})

	// Инициализируем активности
	orderActivities := activities.NewOrderActivities(storage, logger)

	// Регистрируем workflows и activities
	w.RegisterWorkflow(workflows.OrderProcessingWorkflow)

	// Регистрируем активности с кастомными именами
	w.RegisterActivityWithOptions(orderActivities.CreateOrder,
		activity.RegisterOptions{Name: workflows.CreateOrderActivityName})
	w.RegisterActivityWithOptions(orderActivities.CheckInventory,
		activity.RegisterOptions{Name: workflows.CheckInventoryActivityName})
	w.RegisterActivityWithOptions(orderActivities.ProcessPayment,
		activity.RegisterOptions{Name: workflows.ProcessPaymentActivityName})
	w.RegisterActivityWithOptions(orderActivities.NotifyCustomer,
		activity.RegisterOptions{Name: workflows.NotifyCustomerActivityName})

	logger.Info("Worker зарегистрировал workflows и activities")
	logger.Info("Зарегистрированные активности:",
		zap.String("CreateOrder", workflows.CreateOrderActivityName),
		zap.String("CheckInventory", workflows.CheckInventoryActivityName),
		zap.String("ProcessPayment", workflows.ProcessPaymentActivityName),
		zap.String("NotifyCustomer", workflows.NotifyCustomerActivityName))

	// Начинаем прослушивание Task Queue
	logger.Info("Запускаем worker на очереди задач: order_processing_queue")
	err = w.Run(worker.InterruptCh())
	if err != nil {
		logger.Fatal("Не удалось запустить worker", zap.Error(err))
	}

	logger.Info("Worker остановлен")
}
