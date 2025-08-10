package activities

import (
	"context"
	"fmt"
	"order_processing_system/internal/models"
	"order_processing_system/internal/storage"
	"time"

	"go.temporal.io/sdk/activity"
	"go.uber.org/zap"
)

// OrderActivities содержит все activities для обработки заказов
type OrderActivities struct {
	storage *storage.MemoryStorage
	logger  *zap.Logger
}

// NewOrderActivities создает новый экземпляр OrderActivities
func NewOrderActivities(storage *storage.MemoryStorage, logger *zap.Logger) *OrderActivities {
	return &OrderActivities{
		storage: storage,
		logger:  logger,
	}
}

// CreateOrder создает новый заказ
func (a *OrderActivities) CreateOrder(ctx context.Context, order models.Order) (*models.ActivityResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Создание заказа", "orderID", order.ID)

	// Используем контекст для проверки отмены вместо time.Sleep
	select {
	case <-time.After(500 * time.Millisecond):
		// Обычное выполнение
	case <-ctx.Done():
		// Activity была отменена
		logger.Info("Activity отменена во время выполнения", "orderID", order.ID)
		return &models.ActivityResult{
			Success: false,
			Message: "Activity отменена",
		}, ctx.Err()
	}

	// Устанавливаем начальный статус и временные метки
	order.Status = models.StatusCreated
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	// Сохраняем заказ в хранилище
	if err := a.storage.SaveOrder(&order); err != nil {
		a.logger.Error("Не удалось сохранить заказ", zap.Error(err), zap.String("orderID", order.ID))
		return &models.ActivityResult{
			Success: false,
			Message: fmt.Sprintf("Не удалось создать заказ: %v", err),
		}, err
	}

	a.logger.Info("Заказ успешно создан", zap.String("orderID", order.ID))

	return &models.ActivityResult{
		Success: true,
		Message: "Заказ успешно создан",
		Data:    order,
	}, nil
}

// CheckInventory проверяет наличие товара в требуемом количестве
func (a *OrderActivities) CheckInventory(ctx context.Context, productID string, quantity int, orderID string) (*models.ActivityResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Проверка наличия товара", "productID", productID, "quantity", quantity, "orderID", orderID)

	// Используем контекст для проверки отмены вместо time.Sleep
	select {
	case <-time.After(1 * time.Second):
		// Обычное выполнение
	case <-ctx.Done():
		// Activity была отменена
		logger.Info("Activity отменена во время выполнения", "orderID", orderID)
		return &models.ActivityResult{
			Success: false,
			Message: "Activity отменена",
		}, ctx.Err()
	}

	// Проверяем наличие товара
	available := a.storage.CheckInventory(productID, quantity)

	if !available {
		a.logger.Warn("Товар недоступен",
			zap.String("productID", productID),
			zap.Int("quantity", quantity),
			zap.String("orderID", orderID))

		// Обновляем статус заказа на failed
		a.storage.UpdateOrderStatus(orderID, models.StatusFailed, "Товар недоступен")

		return &models.ActivityResult{
			Success: false,
			Message: "Товар недоступен",
		}, fmt.Errorf("товар недоступен для товара %s, количество %d", productID, quantity)
	}

	// Обновляем статус заказа
	a.storage.UpdateOrderStatus(orderID, models.StatusInventoryChecked, "")

	a.logger.Info("Проверка склада успешна", zap.String("orderID", orderID))

	return &models.ActivityResult{
		Success: true,
		Message: "Товар доступен",
		Data:    map[string]interface{}{"available": true},
	}, nil
}

// ProcessPayment обрабатывает платеж за заказ
func (a *OrderActivities) ProcessPayment(ctx context.Context, orderID string, amount float64) (*models.ActivityResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Обработка платежа", "orderID", orderID, "amount", amount)

	// Разбиваем долгую операцию на части для лучшей отзывчивости
	for i := 0; i < 4; i++ {
		select {
		case <-time.After(500 * time.Millisecond):
			// Продолжаем выполнение
			logger.Debug("Прогресс обработки платежа", "orderID", orderID, "step", i+1, "of", 4)
		case <-ctx.Done():
			// Activity была отменена
			logger.Info("Обработка платежа отменена", "orderID", orderID)
			return &models.ActivityResult{
				Success: false,
				Message: "Обработка платежа отменена",
			}, ctx.Err()
		}
	}

	// Обрабатываем платеж
	success := a.storage.ProcessPayment(orderID, amount)

	if !success {
		a.logger.Warn("Платеж завершился неудачно", zap.String("orderID", orderID), zap.Float64("amount", amount))

		// Обновляем статус заказа на failed
		a.storage.UpdateOrderStatus(orderID, models.StatusFailed, "Обработка платежа завершилась неудачно")

		return &models.ActivityResult{
			Success: false,
			Message: "Обработка платежа завершилась неудачно",
		}, fmt.Errorf("платеж завершился неудачно для заказа %s, сумма %.2f", orderID, amount)
	}

	// Обновляем статус заказа
	a.storage.UpdateOrderStatus(orderID, models.StatusPaymentProcessed, "")

	a.logger.Info("Платеж успешно обработан", zap.String("orderID", orderID))

	return &models.ActivityResult{
		Success: true,
		Message: "Платеж успешно обработан",
		Data:    map[string]interface{}{"amount": amount, "processed": true},
	}, nil
}

// NotifyCustomer отправляет уведомление клиенту
func (a *OrderActivities) NotifyCustomer(ctx context.Context, orderID string, customerID string, message string) (*models.ActivityResult, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Отправка уведомления клиенту", "orderID", orderID, "customerID", customerID)

	// Используем контекст для проверки отмены вместо time.Sleep
	select {
	case <-time.After(500 * time.Millisecond):
		// Обычное выполнение
	case <-ctx.Done():
		// Activity была отменена
		logger.Info("Уведомление отменено", "orderID", orderID)
		return &models.ActivityResult{
			Success: false,
			Message: "Уведомление отменено",
		}, ctx.Err()
	}

	// Обновляем статус заказа
	a.storage.UpdateOrderStatus(orderID, models.StatusCustomerNotified, "")

	a.logger.Info("Уведомление клиента успешно отправлено",
		zap.String("orderID", orderID),
		zap.String("customerID", customerID))

	return &models.ActivityResult{
		Success: true,
		Message: "Уведомление клиента успешно отправлено",
		Data:    map[string]interface{}{"notified": true, "message": message},
	}, nil
}
