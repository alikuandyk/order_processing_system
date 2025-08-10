package storage

import (
	"fmt"
	"order_processing_system/internal/models"
	"sync"
	"time"
)

// MemoryStorage обеспечивает хранение заказов в памяти
type MemoryStorage struct {
	orders sync.Map // map[string]*models.Order
	mu     sync.RWMutex
}

// NewMemoryStorage создает новый экземпляр MemoryStorage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{}
}

// SaveOrder сохраняет заказ в память
func (s *MemoryStorage) SaveOrder(order *models.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order.UpdatedAt = time.Now()
	s.orders.Store(order.ID, order)
	return nil
}

// GetOrder получает заказ по ID
func (s *MemoryStorage) GetOrder(orderID string) (*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, ok := s.orders.Load(orderID); ok {
		if order, ok := value.(*models.Order); ok {
			return order, nil
		}
	}
	return nil, fmt.Errorf("заказ с ID %s не найден", orderID)
}

// UpdateOrderStatus обновляет статус заказа
func (s *MemoryStorage) UpdateOrderStatus(orderID string, status models.OrderStatus, errorReason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if value, ok := s.orders.Load(orderID); ok {
		if order, ok := value.(*models.Order); ok {
			order.Status = status
			order.UpdatedAt = time.Now()
			if errorReason != "" {
				order.ErrorReason = errorReason
			}
			s.orders.Store(orderID, order)
			return nil
		}
	}
	return fmt.Errorf("заказ с ID %s не найден", orderID)
}

// GetAllOrders возвращает все заказы
func (s *MemoryStorage) GetAllOrders() ([]*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var orders []*models.Order
	s.orders.Range(func(key, value interface{}) bool {
		if order, ok := value.(*models.Order); ok {
			orders = append(orders, order)
		}
		return true
	})

	return orders, nil
}

// CheckInventory симулирует проверку наличия товара на складе
func (s *MemoryStorage) CheckInventory(productID string, quantity int) bool {
	// Симулируем доступность товаров - для демонстрации
	// товары с четной последней цифрой считаются доступными
	if len(productID) > 0 {
		lastChar := productID[len(productID)-1]
		return (lastChar-'0')%2 == 0
	}
	return true
}

// ProcessPayment симулирует обработку платежа
func (s *MemoryStorage) ProcessPayment(orderID string, amount float64) bool {
	// Симулируем неуспешную оплату для сумм свыше 1000
	return amount <= 1000
}

// Storage глобальный экземпляр хранилища
var Storage = NewMemoryStorage()
