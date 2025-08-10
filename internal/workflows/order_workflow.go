package workflows

import (
	"fmt"
	"order_processing_system/internal/models"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	// Названия workflow и activities
	OrderProcessingWorkflowName = "OrderProcessingWorkflow"
	CreateOrderActivityName     = "CreateOrder"
	CheckInventoryActivityName  = "CheckInventory"
	ProcessPaymentActivityName  = "ProcessPayment"
	NotifyCustomerActivityName  = "NotifyCustomer"

	// Названия сигналов
	CancelOrderSignalName = "CancelOrder"

	// Названия запросов
	GetWorkflowStateQueryName = "GetWorkflowState"
)

// OrderProcessingWorkflow обрабатывает заказ через несколько этапов
func OrderProcessingWorkflow(ctx workflow.Context, input models.OrderWorkflowInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Запуск workflow обработки заказа", "orderID", input.Order.ID)

	// Инициализируем состояние workflow
	state := models.OrderWorkflowState{
		Order:          input.Order,
		CurrentStep:    "starting",
		CompletedSteps: []string{},
		LastUpdated:    workflow.Now(ctx),
		IsCancelled:    false,
	}

	// Настраиваем параметры activity с более коротким timeout для лучшей отзывчивости отмены
	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 2,  // Сократили время
		HeartbeatTimeout:    time.Second * 10, // Добавили heartbeat
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second * 1,
			BackoffCoefficient: 2.0,
			MaximumInterval:    time.Second * 30, // Сократили максимальный интервал
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	// Настраиваем обработчик запросов для состояния workflow
	err := workflow.SetQueryHandler(ctx, GetWorkflowStateQueryName, func() (models.OrderWorkflowState, error) {
		return state, nil
	})
	if err != nil {
		logger.Error("Не удалось установить обработчик запросов", "error", err)
		return err
	}

	// Настраиваем обработчик сигналов для отмены заказа
	cancelChannel := workflow.GetSignalChannel(ctx, CancelOrderSignalName)

	// Вспомогательная функция для выполнения activity с поддержкой отмены
	executeActivityWithCancellation := func(activityName string, args ...interface{}) (*models.ActivityResult, error) {
		selector := workflow.NewSelector(ctx)

		// Выполняем activity
		future := workflow.ExecuteActivity(ctx, activityName, args...)
		selector.AddFuture(future, func(f workflow.Future) {
			// Activity завершилась
		})

		// Прослушиваем сигналы отмены
		selector.AddReceive(cancelChannel, func(c workflow.ReceiveChannel, more bool) {
			if more {
				var cancelReason string
				c.Receive(ctx, &cancelReason)
				logger.Info("Получен сигнал отмены", "orderID", input.Order.ID, "reason", cancelReason)
				state.IsCancelled = true
				state.CurrentStep = "cancelled"
				state.LastUpdated = workflow.Now(ctx)
			}
		})

		selector.Select(ctx)

		if state.IsCancelled {
			return nil, fmt.Errorf("workflow отменен")
		}

		var result models.ActivityResult
		err := future.Get(ctx, &result)
		return &result, err
	}

	// Шаг 1: Создание заказа
	if state.IsCancelled {
		logger.Info("Workflow отменен до создания заказа", "orderID", input.Order.ID)
		return nil
	}

	state.CurrentStep = "creating_order"
	state.LastUpdated = workflow.Now(ctx)

	createResult, err := executeActivityWithCancellation(CreateOrderActivityName, input.Order)
	if err != nil {
		if state.IsCancelled {
			logger.Info("Workflow отменен во время создания заказа", "orderID", input.Order.ID)
			return nil
		}
		logger.Error("Activity создания заказа завершилась неудачно", "error", err)
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("не удалось создать заказ: %w", err)
	}

	if !createResult.Success {
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("создание заказа завершилось неудачно: %s", createResult.Message)
	}

	state.CompletedSteps = append(state.CompletedSteps, "order_created")
	state.LastUpdated = workflow.Now(ctx)
	logger.Info("Заказ успешно создан", "orderID", input.Order.ID)

	// Шаг 2: Проверка наличия товара
	if state.IsCancelled {
		logger.Info("Workflow отменен до проверки склада", "orderID", input.Order.ID)
		return nil
	}

	state.CurrentStep = "checking_inventory"
	state.LastUpdated = workflow.Now(ctx)

	inventoryResult, err := executeActivityWithCancellation(CheckInventoryActivityName,
		input.Order.ProductID, input.Order.Quantity, input.Order.ID)
	if err != nil {
		if state.IsCancelled {
			logger.Info("Workflow отменен во время проверки склада", "orderID", input.Order.ID)
			return nil
		}
		logger.Error("Activity проверки склада завершилась неудачно", "error", err)
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("не удалось проверить наличие товара: %w", err)
	}

	if !inventoryResult.Success {
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("проверка склада завершилась неудачно: %s", inventoryResult.Message)
	}

	state.CompletedSteps = append(state.CompletedSteps, "inventory_checked")
	state.InventoryAvailable = true
	state.LastUpdated = workflow.Now(ctx)
	logger.Info("Проверка склада завершена", "orderID", input.Order.ID)

	// Шаг 3: Обработка платежа
	if state.IsCancelled {
		logger.Info("Workflow отменен до обработки платежа", "orderID", input.Order.ID)
		return nil
	}

	state.CurrentStep = "processing_payment"
	state.LastUpdated = workflow.Now(ctx)

	paymentResult, err := executeActivityWithCancellation(ProcessPaymentActivityName,
		input.Order.ID, input.Order.Amount)
	if err != nil {
		if state.IsCancelled {
			logger.Info("Workflow отменен во время обработки платежа", "orderID", input.Order.ID)
			return nil
		}
		logger.Error("Activity обработки платежа завершилась неудачно", "error", err)
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("не удалось обработать платеж: %w", err)
	}

	if !paymentResult.Success {
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("обработка платежа завершилась неудачно: %s", paymentResult.Message)
	}

	state.CompletedSteps = append(state.CompletedSteps, "payment_processed")
	state.PaymentSuccessful = true
	state.LastUpdated = workflow.Now(ctx)
	logger.Info("Платеж успешно обработан", "orderID", input.Order.ID)

	// Шаг 4: Уведомление клиента
	if state.IsCancelled {
		logger.Info("Workflow отменен до уведомления клиента", "orderID", input.Order.ID)
		return nil
	}

	state.CurrentStep = "notifying_customer"
	state.LastUpdated = workflow.Now(ctx)

	notificationMessage := fmt.Sprintf("Ваш заказ %s был успешно обработан!", input.Order.ID)
	notificationResult, err := executeActivityWithCancellation(NotifyCustomerActivityName,
		input.Order.ID, input.Order.CustomerID, notificationMessage)
	if err != nil {
		if state.IsCancelled {
			logger.Info("Workflow отменен во время уведомления клиента", "orderID", input.Order.ID)
			return nil
		}
		logger.Error("Activity уведомления клиента завершилась неудачно", "error", err)
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("не удалось уведомить клиента: %w", err)
	}

	if !notificationResult.Success {
		state.CurrentStep = "failed"
		state.LastUpdated = workflow.Now(ctx)
		return fmt.Errorf("уведомление клиента завершилось неудачно: %s", notificationResult.Message)
	}

	state.CompletedSteps = append(state.CompletedSteps, "customer_notified")
	state.NotificationSent = true
	state.CurrentStep = "completed"
	state.LastUpdated = workflow.Now(ctx)

	logger.Info("Workflow обработки заказа успешно завершен", "orderID", input.Order.ID)

	return nil
}
