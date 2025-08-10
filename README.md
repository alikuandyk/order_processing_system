# Система обработки заказов - Тестовое задание Forte по интеграции

Система обработки заказов, построенная с использованием Temporal.io.

## 🏗️ Архитектура решения

### Компоненты системы:

1. **Temporal Workflows** - Оркестрация бизнес-процессов
2. **Temporal Activities** - Отдельные бизнес-операции
3. **Web API** - REST API для управления заказами
4. **Web Interface** - Пользовательский интерфейс
5. **In-Memory Storage** - Хранение данных (для демонстрации)

### Структура проекта:

```
order_processing_system/
├── cmd/
│   ├── worker/main.go          # Temporal Worker
│   └── server/main.go          # Web Server
├── internal/
│   ├── activities/             # Temporal Activities
│   ├── workflows/              # Temporal Workflows
│   ├── handlers/               # HTTP Handlers
│   ├── models/                 # Модели данных
│   └── storage/                # Хранилище данных
├── web/static/                 # Веб-интерфейс
├── docker-compose.yml          # Temporal Server
└── README.md
```

## 🚀 Установка и запуск

### Предварительные требования:

- Go 1.21+
- Docker и Docker Compose
- Git

### 1. Установка зависимостей:

```bash
# Клонирование репозитория
git clone https://github.com/alikuandyk/order_processing_system
cd order_processing_system

# Инициализация Go модуля и установка зависимостей
go mod init order_processing_system
go get go.temporal.io/sdk@latest
go get github.com/gin-gonic/gin@latest
go get github.com/google/uuid@latest
go get go.uber.org/zap@latest
go mod tidy
```

### 2. Запуск Temporal Server:

```bash
# Запуск Temporal Server с помощью Docker Compose
docker-compose up -d

# Проверка статуса контейнеров
docker-compose ps
```

**Важно:** Дождитесь полного запуска всех сервисов (особенно PostgreSQL и Temporal Server).

### 3. Запуск Temporal Worker:

```bash
# В отдельном терминале
go run cmd/worker/main.go
```

Вывод должен содержать:
```
{"level":"info","ts":...,"msg":"Запуск Temporal worker"}
{"level":"info","ts":...,"msg":"Worker зарегистрировал workflows и activities"}
{"level":"info","ts":...,"msg":"Запуск worker в очереди задач: order_processing_queue"}
```

### 4. Запуск Web Server:

```bash
# В другом терминале
go run cmd/server/main.go
```

Сервер запустится на порту 8080.

## 📋 Использование системы

### Доступные интерфейсы:

#### Веб-интерфейс вашего приложения
- **URL**: http://localhost:8080
- **Функции**: создание заказов, просмотр статусов, отмена заказов

#### Temporal UI (административный интерфейс)
- **URL**: http://localhost:8233
- **Функции**: мониторинг workflow, просмотр истории выполнения, отладка

### API Endpoints:

- `POST /api/v1/orders` - Создание заказа
- `GET /api/v1/orders` - Получение всех заказов
- `GET /api/v1/orders/:id` - Получение заказа по ID
- `GET /api/v1/workflows/:workflow_id/status` - Статус workflow
- `POST /api/v1/workflows/:workflow_id/cancel` - Отмена заказа

## 🔄 Процесс обработки заказа

### Workflow включает 4 этапа:

1. **Создание заказа** (`CreateOrder`)
    - Валидация данных
    - Сохранение в хранилище
    - Установка начального статуса

2. **Проверка наличия товара** (`CheckInventory`)
    - Симуляция запроса к складу
    - Логика: товары с четной последней цифрой ID доступны

3. **Обработка платежа** (`ProcessPayment`)
    - Симуляция платежной системы
    - Логика: платежи свыше $1000 завершаются ошибкой

4. **Уведомление клиента** (`NotifyCustomer`)
    - Отправка уведомления об успешной обработке

### Обработка ошибок:

- **Политика повторов**: 3 попытки с экспоненциальной задержкой
- **Таймауты**: 2 минуты на каждую Activity
- **Логирование**: Каждый шаг логируется

### Сигналы и запросы:

- **Сигнал `CancelOrder`**: Отмена заказа на любом этапе
- **Запрос `GetWorkflowState`**: Получение текущего состояния

## 🧪 Тестирование функций

### Тест успешного сценария:
```json
POST /api/v1/orders
{
  "customer_id": "customer-123",
  "product_id": "product-456",
  "quantity": 2,
  "amount": 99.99
}
```

### Тест отсутствия товара:
```json
{
  "customer_id": "customer-123",
  "product_id": "product-457",  // нечетная последняя цифра
  "quantity": 1,
  "amount": 50.00
}
```

### Тест неудачного платежа:
```json
{
  "customer_id": "customer-123",
  "product_id": "product-456",
  "quantity": 1,
  "amount": 1500.00  // больше $1000
}
```

### Тест отмены заказа:
1. Создайте заказ
2. Используйте Workflow ID для отмены:
```json
POST /api/v1/workflows/{workflow_id}/cancel
{
  "reason": "Отменен клиентом"
}
```

## 📊 Мониторинг и отладка

### Логи Worker:
```bash
# Просмотр логов worker
go run cmd/worker/main.go
```

### Логи Server:
```bash
# Просмотр логов server
go run cmd/server/main.go
```

### Temporal UI:
- Переходите в Temporal UI (http://localhost:8233) для просмотра Workflows
- Отслеживайте выполнение Activities
- Просматривайте историю событий

### Логи Docker:
```bash
# Логи Temporal Server
docker-compose logs temporal

# Логи всех сервисов
docker-compose logs
```
