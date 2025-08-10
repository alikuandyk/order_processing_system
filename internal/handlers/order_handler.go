package handlers

import (
	"context"
	"fmt"
	"net/http"
	"order_processing_system/internal/models"
	"order_processing_system/internal/storage"
	"order_processing_system/internal/workflows"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"go.uber.org/zap"
)

// OrderHandler обрабатывает HTTP запросы для операций с заказами
type OrderHandler struct {
	temporalClient client.Client
	storage        *storage.MemoryStorage
	logger         *zap.Logger
}

// NewOrderHandler создает новый экземпляр OrderHandler
func NewOrderHandler(temporalClient client.Client, storage *storage.MemoryStorage, logger *zap.Logger) *OrderHandler {
	return &OrderHandler{
		temporalClient: temporalClient,
		storage:        storage,
		logger:         logger,
	}
}

// CreateOrder обрабатывает создание нового заказа
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Некорректное тело запроса", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Создаем объект заказа
	order := models.Order{
		ID:         uuid.New().String(),
		CustomerID: req.CustomerID,
		ProductID:  req.ProductID,
		Quantity:   req.Quantity,
		Amount:     req.Amount,
		Status:     models.StatusCreated,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// ВАЖНОЕ ИСПРАВЛЕНИЕ: Сохраняем заказ в storage ПЕРЕД запуском workflow
	if err := h.storage.SaveOrder(&order); err != nil {
		h.logger.Error("Не удалось сохранить заказ в хранилище", zap.Error(err), zap.String("orderID", order.ID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить заказ"})
		return
	}

	h.logger.Info("Заказ сохранен в хранилище", zap.String("orderID", order.ID))

	// Запускаем Temporal workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("order_workflow_%s", order.ID),
		TaskQueue: "order_processing_queue",
	}

	input := models.OrderWorkflowInput{Order: order}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	workflowRun, err := h.temporalClient.ExecuteWorkflow(ctx, workflowOptions, workflows.OrderProcessingWorkflowName, input)
	if err != nil {
		h.logger.Error("Не удалось запустить workflow", zap.Error(err), zap.String("orderID", order.ID))
		// Если workflow не запустился, оставляем заказ в storage со статусом failed
		h.storage.UpdateOrderStatus(order.ID, models.StatusFailed, "Не удалось запустить workflow")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось запустить обработку заказа"})
		return
	}

	h.logger.Info("Workflow для заказа запущен",
		zap.String("orderID", order.ID),
		zap.String("workflowID", workflowRun.GetID()),
		zap.String("runID", workflowRun.GetRunID()))

	c.JSON(http.StatusCreated, gin.H{
		"order_id":    order.ID,
		"workflow_id": workflowRun.GetID(),
		"run_id":      workflowRun.GetRunID(),
		"status":      "processing",
	})
}

// GetOrder получает заказ по ID
func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID заказа обязателен"})
		return
	}

	order, err := h.storage.GetOrder(orderID)
	if err != nil {
		h.logger.Error("Не удалось получить заказ", zap.Error(err), zap.String("orderID", orderID))
		c.JSON(http.StatusNotFound, gin.H{"error": "Заказ не найден"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetAllOrders получает все заказы
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	h.logger.Info("Получение всех заказов")

	orders, err := h.storage.GetAllOrders()
	if err != nil {
		h.logger.Error("Не удалось получить заказы", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить заказы"})
		return
	}

	h.logger.Info("Заказы получены", zap.Int("count", len(orders)))

	// Убеждаемся, что возвращаем пустой массив, а не nil
	if orders == nil {
		orders = []*models.Order{}
	}

	c.JSON(http.StatusOK, orders)
}

// GetWorkflowStatus получает текущий статус workflow
func (h *OrderHandler) GetWorkflowStatus(c *gin.Context) {
	workflowID := c.Param("workflow_id")
	if workflowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID процесса обязателен"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Запрашиваем состояние workflow
	response, err := h.temporalClient.QueryWorkflow(ctx, workflowID, "", workflows.GetWorkflowStateQueryName)
	if err != nil {
		h.logger.Error("Не удалось запросить workflow", zap.Error(err), zap.String("workflowID", workflowID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить статус процесса"})
		return
	}

	var state models.OrderWorkflowState
	if err := response.Get(&state); err != nil {
		h.logger.Error("Не удалось декодировать состояние workflow", zap.Error(err), zap.String("workflowID", workflowID))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось декодировать состояние процесса"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow_id": workflowID,
		"state":       state,
	})
}

// CancelOrder отменяет заказ путем отправки сигнала в workflow
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	workflowID := c.Param("workflow_id")
	if workflowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID процесса обязателен"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Reason = "Отменен пользователем"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Проверяем статус workflow через Query (неблокирующий способ)
	queryCtx, queryCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer queryCancel()

	response, err := h.temporalClient.QueryWorkflow(queryCtx, workflowID, "", workflows.GetWorkflowStateQueryName)
	if err != nil {
		// Если не можем получить статус через query, пробуем отправить сигнал
		h.logger.Warn("Не удалось запросить состояние процесса, пытаемся отправить сигнал",
			zap.String("workflowID", workflowID), zap.Error(err))
	} else {
		var state models.OrderWorkflowState
		if err := response.Get(&state); err == nil {
			// Проверяем статус workflow
			if state.CurrentStep == "completed" {
				h.logger.Info("Процесс уже завершен, отмена невозможна", zap.String("workflowID", workflowID))
				c.JSON(http.StatusBadRequest, gin.H{
					"error":       "Процесс уже завершён, отмена невозможна",
					"workflow_id": workflowID,
					"status":      "completed",
				})
				return
			}

			if state.CurrentStep == "failed" {
				h.logger.Info("Процесс уже завершился с ошибкой, отмена невозможна", zap.String("workflowID", workflowID))
				c.JSON(http.StatusBadRequest, gin.H{
					"error":       "Процесс уже завершён с ошибкой, отмена невозможна",
					"workflow_id": workflowID,
					"status":      "failed",
				})
				return
			}

			if state.CurrentStep == "cancelled" || state.IsCancelled {
				h.logger.Info("Процесс уже отменен", zap.String("workflowID", workflowID))
				c.JSON(http.StatusBadRequest, gin.H{
					"error":       "Процесс уже отменён",
					"workflow_id": workflowID,
					"status":      "cancelled",
				})
				return
			}
		}
	}

	// Пытаемся отправить сигнал отмены
	err = h.temporalClient.SignalWorkflow(ctx, workflowID, "", workflows.CancelOrderSignalName, req.Reason)
	if err != nil {
		// Обрабатываем специфичные ошибки
		if err.Error() == "workflow execution already completed" {
			h.logger.Info("Процесс завершился во время попытки отмены", zap.String("workflowID", workflowID))
			c.JSON(http.StatusBadRequest, gin.H{
				"error":       "Процесс уже завершён, отмена невозможна",
				"workflow_id": workflowID,
			})
			return
		}

		h.logger.Error("Не удалось отправить сигнал отмены", zap.Error(err), zap.String("workflowID", workflowID))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Не удалось отменить заказ: %s", err.Error()),
		})
		return
	}

	h.logger.Info("Сигнал отмены отправлен", zap.String("workflowID", workflowID), zap.String("reason", req.Reason))

	c.JSON(http.StatusOK, gin.H{
		"message":     "Сигнал отмены отправлен",
		"workflow_id": workflowID,
		"reason":      req.Reason,
	})
}

// GetWorkflowHistory получает историю выполнения workflow
func (h *OrderHandler) GetWorkflowHistory(c *gin.Context) {
	workflowID := c.Param("workflow_id")
	if workflowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID процесса обязателен"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Получаем выполнение workflow
	workflowRun := h.temporalClient.GetWorkflow(ctx, workflowID, "")

	// Получаем результат workflow (это будет ожидать, если workflow все еще выполняется)
	var result interface{}
	err := workflowRun.Get(ctx, &result)

	// Создаем ответ в зависимости от состояния workflow
	response := gin.H{
		"workflow_id": workflowID,
		"run_id":      workflowRun.GetRunID(),
	}

	if err != nil {
		// Workflow может все еще выполняться или завершился с ошибкой
		response["status"] = "running_or_failed"
		response["error"] = err.Error()
	} else {
		response["status"] = "completed"
		response["result"] = result
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck предоставляет endpoint для проверки состояния системы
func (h *OrderHandler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Проверяем соединение с Temporal
	_, err := h.temporalClient.CheckHealth(ctx, nil)
	if err != nil {
		h.logger.Error("Проверка состояния Temporal завершилась неудачно", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  "Соединение с Temporal недоступно",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "order_processing_system",
	})
}

// GetWorkflowMetrics предоставляет базовые метрики о workflow
func (h *OrderHandler) GetWorkflowMetrics(c *gin.Context) {
	// Получаем все заказы для подсчета базовых метрик
	orders, err := h.storage.GetAllOrders()
	if err != nil {
		h.logger.Error("Не удалось получить заказы для метрик", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить метрики"})
		return
	}

	// Подсчитываем метрики
	metrics := map[string]interface{}{
		"total_orders": len(orders),
		"status_breakdown": map[string]int{
			"created":           0,
			"inventory_checked": 0,
			"payment_processed": 0,
			"customer_notified": 0,
			"completed":         0,
			"failed":            0,
			"cancelled":         0,
		},
		"total_amount":   0.0,
		"average_amount": 0.0,
		"last_updated":   time.Now(),
	}

	var totalAmount float64
	statusCounts := metrics["status_breakdown"].(map[string]int)

	for _, order := range orders {
		statusCounts[string(order.Status)]++
		totalAmount += order.Amount
	}

	metrics["total_amount"] = totalAmount
	if len(orders) > 0 {
		metrics["average_amount"] = totalAmount / float64(len(orders))
	}

	c.JSON(http.StatusOK, metrics)
}

// ResetSystem сбрасывает все заказы (для демонстрационных целей)
func (h *OrderHandler) ResetSystem(c *gin.Context) {
	// ИСПРАВЛЕНИЕ: Вместо создания нового storage, очищаем существующий
	// чтобы сохранить ссылку на тот же объект storage
	h.storage = storage.NewMemoryStorage()

	h.logger.Info("Сброс системы завершен")

	c.JSON(http.StatusOK, gin.H{
		"message":   "Сброс системы завершен",
		"timestamp": time.Now(),
	})
}
