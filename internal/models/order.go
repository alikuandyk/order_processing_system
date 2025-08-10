package models

import "time"

// OrderStatus представляет текущий статус заказа
type OrderStatus string

const (
	StatusCreated          OrderStatus = "created"
	StatusInventoryChecked OrderStatus = "inventory_checked"
	StatusPaymentProcessed OrderStatus = "payment_processed"
	StatusCustomerNotified OrderStatus = "customer_notified"
	StatusCompleted        OrderStatus = "completed"
	StatusCancelled        OrderStatus = "cancelled"
	StatusFailed           OrderStatus = "failed"
)

// Order представляет заказ в системе
type Order struct {
	ID          string      `json:"id"`
	CustomerID  string      `json:"customer_id"`
	ProductID   string      `json:"product_id"`
	Quantity    int         `json:"quantity"`
	Amount      float64     `json:"amount"`
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	ErrorReason string      `json:"error_reason,omitempty"`
}

// CreateOrderRequest представляет запрос на создание нового заказа
type CreateOrderRequest struct {
	CustomerID string  `json:"customer_id" binding:"required"`
	ProductID  string  `json:"product_id" binding:"required"`
	Quantity   int     `json:"quantity" binding:"required,min=1"`
	Amount     float64 `json:"amount" binding:"required,min=0"`
}

// OrderWorkflowInput представляет входные данные для workflow обработки заказов
type OrderWorkflowInput struct {
	Order Order `json:"order"`
}

// OrderWorkflowState представляет текущее состояние workflow
type OrderWorkflowState struct {
	Order              Order     `json:"order"`
	CurrentStep        string    `json:"current_step"`
	CompletedSteps     []string  `json:"completed_steps"`
	LastUpdated        time.Time `json:"last_updated"`
	InventoryAvailable bool      `json:"inventory_available"`
	PaymentSuccessful  bool      `json:"payment_successful"`
	NotificationSent   bool      `json:"notification_sent"`
	IsCancelled        bool      `json:"is_cancelled"`
}

// ActivityResult представляет результат выполнения activity
type ActivityResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}
