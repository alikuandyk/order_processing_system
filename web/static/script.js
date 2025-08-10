class OrderProcessingApp {
    constructor() {
        this.baseURL = '/api/v1';
        this.lastKnownStatus = null;
        this.isManualStatusCheck = false;
        this.currentWorkflowId = '';  // Отслеживание текущего ID процесса
        this.init();
    }

    init() {
        this.bindEvents();
        this.loadAllOrders();
        this.startPeriodicUpdates();
    }

    bindEvents() {
        // Отправка формы заказа
        document.getElementById('orderForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.createOrder();
        });

        // Кнопка проверки статуса - ОБНОВЛЕННЫЙ ОБРАБОТЧИК
        document.getElementById('checkStatusBtn').addEventListener('click', () => {
            this.isManualStatusCheck = true;  // Устанавливаем флаг ручной проверки
            this.checkWorkflowStatus();
        });

        // Кнопка отмены заказа
        document.getElementById('cancelOrderBtn').addEventListener('click', () => {
            this.cancelOrder();
        });

        // Кнопка обновления списка заказов
        document.getElementById('refreshOrdersBtn').addEventListener('click', () => {
            this.loadAllOrders();
        });

        // Enter на поле ID процесса
        document.getElementById('workflowIdInput').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.isManualStatusCheck = true;  // Устанавливаем флаг ручной проверки
                this.checkWorkflowStatus();
            }
        });

        // Сброс отслеживания статуса при изменении ID процесса
        document.getElementById('workflowIdInput').addEventListener('input', (e) => {
            if (e.target.value.trim() !== this.currentWorkflowId) {
                this.resetStatusTracking();
                this.currentWorkflowId = e.target.value.trim();
                this.clearStatusResult(); // Очищаем предыдущий результат
            }
        });

        // Кнопка метрик
        const metricsBtn = document.getElementById('metricsBtn');
        if (metricsBtn) {
            metricsBtn.addEventListener('click', () => {
                this.loadMetrics();
            });
        }

        // Кнопка сброса системы
        const resetBtn = document.getElementById('resetSystemBtn');
        if (resetBtn) {
            resetBtn.addEventListener('click', () => {
                this.resetSystem();
            });
        }
    }

    async createOrder() {
        try {
            const formData = new FormData(document.getElementById('orderForm'));
            const orderData = {
                customer_id: formData.get('customer_id'),
                product_id: formData.get('product_id'),
                quantity: parseInt(formData.get('quantity')),
                amount: parseFloat(formData.get('amount'))
            };

            this.showNotification('Создание заказа...', 'info');

            const response = await fetch(`${this.baseURL}/orders`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(orderData)
            });

            const result = await response.json();

            if (response.ok) {
                this.showNotification(
                    `Заказ успешно создан! ID заказа: ${result.order_id}`,
                    'success'
                );

                // Устанавливаем ID процесса для удобства проверки статуса
                document.getElementById('workflowIdInput').value = result.workflow_id;

                // Сбрасываем форму
                document.getElementById('orderForm').reset();

                // Обновляем список заказов
                setTimeout(() => this.loadAllOrders(), 1000);

                // Автоматически проверяем статус через короткое время
                setTimeout(() => this.checkWorkflowStatus(), 2000);
            } else {
                this.showNotification(`Ошибка: ${result.error}`, 'error');
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
        }
    }

    async checkWorkflowStatus() {
        const workflowId = document.getElementById('workflowIdInput').value.trim();
        if (!workflowId) {
            this.showNotification('Введите ID процесса', 'warning');
            return;
        }

        try {
            // Сохраняем предыдущий статус для сравнения
            const previousStatus = this.lastKnownStatus;

            const response = await fetch(`${this.baseURL}/workflows/${workflowId}/status`);
            const result = await response.json();

            if (response.ok) {
                const currentStatus = result.state.current_step;
                const isCompleted = currentStatus === 'completed';
                const isFailed = currentStatus === 'failed';
                const isCancelled = currentStatus === 'cancelled';

                // Отображаем статус
                this.displayWorkflowStatus(result);

                // Сохраняем текущий статус
                this.lastKnownStatus = currentStatus;

                // Показываем уведомления в зависимости от изменений статуса
                if (!previousStatus) {
                    // Первый запрос статуса
                    this.showNotification(`Текущий статус: ${this.getStatusDisplayName(currentStatus)}`, 'info');
                } else if (previousStatus !== currentStatus) {
                    // Статус изменился
                    if (isCompleted) {
                        this.showNotification('🎉 Заказ успешно обработан!', 'success');
                    } else if (isFailed) {
                        this.showNotification('❌ Обработка заказа завершилась ошибкой', 'error');
                    } else if (isCancelled) {
                        this.showNotification('⚠️ Заказ был отменен', 'warning');
                    } else {
                        this.showNotification(
                            `Статус обновлен: ${this.getStatusDisplayName(previousStatus)} → ${this.getStatusDisplayName(currentStatus)}`,
                            'info'
                        );
                    }
                } else {
                    // Статус не изменился - показываем только при ручном запросе
                    if (this.isManualStatusCheck) {
                        this.showNotification(`Статус: ${this.getStatusDisplayName(currentStatus)}`, 'info');
                    }
                }

                // Сбрасываем флаг ручной проверки
                this.isManualStatusCheck = false;

            } else {
                this.showNotification(`Ошибка: ${result.error}`, 'error');
                this.clearStatusResult();
                this.lastKnownStatus = null;
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
            this.clearStatusResult();
            this.lastKnownStatus = null;
        }
    }

    // Функция для красивого отображения названий статусов
    getStatusDisplayName(status) {
        const statusNames = {
            'starting': 'Запуск',
            'creating_order': 'Создание заказа',
            'checking_inventory': 'Проверка склада',
            'processing_payment': 'Обработка платежа',
            'notifying_customer': 'Уведомление клиента',
            'completed': 'Завершено',
            'failed': 'Ошибка',
            'cancelled': 'Отменено'
        };

        return statusNames[status] || status.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase());
    }

    async cancelOrder() {
        const workflowId = document.getElementById('workflowIdInput').value.trim();
        if (!workflowId) {
            this.showNotification('Введите ID процесса', 'warning');
            return;
        }

        try {
            // Сначала проверяем статус процесса
            const statusResponse = await fetch(`${this.baseURL}/workflows/${workflowId}/status`);
            const statusResult = await statusResponse.json();

            if (statusResponse.ok) {
                const currentStep = statusResult.state.current_step;

                // Проверяем, можно ли отменить процесс
                if (currentStep === 'completed') {
                    this.showNotification('Невозможно отменить: заказ уже обработан', 'warning');
                    return;
                }

                if (currentStep === 'failed') {
                    this.showNotification('Невозможно отменить: заказ уже завершился с ошибкой', 'warning');
                    return;
                }

                if (currentStep === 'cancelled' || statusResult.state.is_cancelled) {
                    this.showNotification('Заказ уже отменен', 'warning');
                    return;
                }
            } else {
                // Если не можем получить статус, предупреждаем пользователя
                if (!confirm('Не удается проверить статус процесса. Все равно попытаться отменить?')) {
                    return;
                }
            }

            // Подтверждение отмены
            if (!confirm('Вы уверены, что хотите отменить этот заказ?')) {
                return;
            }

            // Отправляем запрос на отмену
            const response = await fetch(`${this.baseURL}/workflows/${workflowId}/cancel`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    reason: 'Отменен пользователем через веб-интерфейс'
                })
            });

            const result = await response.json();

            if (response.ok) {
                this.showNotification('Сигнал отмены успешно отправлен', 'success');
                // Обновляем статус через короткое время
                setTimeout(() => this.checkWorkflowStatus(), 1000);
            } else {
                // Обрабатываем специфичные ошибки
                if (result.error && result.error.includes('уже завершён')) {
                    this.showNotification('Невозможно отменить: процесс уже завершен', 'warning');
                } else {
                    this.showNotification(`Ошибка: ${result.error}`, 'error');
                }
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
        }
    }

    async loadAllOrders() {
        try {
            const response = await fetch(`${this.baseURL}/orders`);
            const orders = await response.json();

            if (response.ok) {
                this.displayAllOrders(orders);
            } else {
                this.showNotification(`Ошибка загрузки заказов: ${orders.error}`, 'error');
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
        }
    }

    async loadMetrics() {
        try {
            const response = await fetch(`${this.baseURL}/metrics`);
            const metrics = await response.json();

            if (response.ok) {
                this.displayMetrics(metrics);
                this.showNotification('Метрики загружены', 'success');
            } else {
                this.showNotification(`Ошибка загрузки метрик: ${metrics.error}`, 'error');
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
        }
    }

    async resetSystem() {
        if (!confirm('Вы уверены, что хотите сбросить всю систему? Это удалит все заказы!')) {
            return;
        }

        try {
            const response = await fetch(`${this.baseURL}/reset`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                }
            });

            const result = await response.json();

            if (response.ok) {
                this.showNotification('Система успешно сброшена', 'success');
                this.loadAllOrders();
                this.clearStatusResult();
                document.getElementById('workflowIdInput').value = '';
            } else {
                this.showNotification(`Ошибка сброса системы: ${result.error}`, 'error');
            }
        } catch (error) {
            this.showNotification(`Ошибка сети: ${error.message}`, 'error');
        }
    }

    displayWorkflowStatus(result) {
        const statusDiv = document.getElementById('statusResult');
        const state = result.state;

        let statusClass = '';
        if (state.current_step === 'completed') statusClass = 'status-completed';
        else if (state.current_step === 'failed') statusClass = 'status-failed';
        else if (state.current_step === 'cancelled') statusClass = 'status-cancelled';

        statusDiv.innerHTML = `
            <h3>Статус процесса</h3>
            <div class="workflow-state">
                <div class="state-item">
                    <span class="state-label">ID процесса:</span>
                    <span class="state-value">${result.workflow_id}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">ID заказа:</span>
                    <span class="state-value">${state.order.id}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Текущий шаг:</span>
                    <span class="state-value ${statusClass}">${this.getStatusDisplayName(state.current_step)}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">ID клиента:</span>
                    <span class="state-value">${state.order.customer_id}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">ID товара:</span>
                    <span class="state-value">${state.order.product_id}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Сумма:</span>
                    <span class="state-value">$${state.order.amount.toFixed(2)}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Завершенные шаги:</span>
                    <span class="state-value">${state.completed_steps.length > 0 ? state.completed_steps.join(', ') : 'Нет'}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Последнее обновление:</span>
                    <span class="state-value">${new Date(state.last_updated).toLocaleString('ru-RU')}</span>
                </div>
                ${state.is_cancelled ? `
                <div class="state-item">
                    <span class="state-label">Статус:</span>
                    <span class="state-value status-cancelled">ОТМЕНЕН</span>
                </div>
                ` : ''}
                <div class="state-item">
                    <span class="state-label">Товар доступен:</span>
                    <span class="state-value">${state.inventory_available ? '✅ Да' : '❌ Нет'}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Платеж успешен:</span>
                    <span class="state-value">${state.payment_successful ? '✅ Да' : '❌ Нет'}</span>
                </div>
                <div class="state-item">
                    <span class="state-label">Уведомление отправлено:</span>
                    <span class="state-value">${state.notification_sent ? '✅ Да' : '❌ Нет'}</span>
                </div>
            </div>
        `;
    }

    displayAllOrders(orders) {
        const ordersDiv = document.getElementById('ordersList');

        if (!orders || orders.length === 0) {
            ordersDiv.innerHTML = '<p style="text-align: center; color: #7f8c8d; font-style: italic;">Заказы не найдены</p>';
            return;
        }

        // Сортируем заказы по дате создания (новые сверху)
        orders.sort((a, b) => new Date(b.created_at) - new Date(a.created_at));

        const ordersHTML = orders.map(order => {
            let statusClass = '';
            let statusIcon = '';

            switch (order.status) {
                case 'completed':
                    statusClass = 'status-completed';
                    statusIcon = '✅';
                    break;
                case 'failed':
                    statusClass = 'status-failed';
                    statusIcon = '❌';
                    break;
                case 'cancelled':
                    statusClass = 'status-cancelled';
                    statusIcon = '⚠️';
                    break;
                default:
                    statusClass = '';
                    statusIcon = '⏳';
            }

            // Переводим статусы на русский
            const statusTranslations = {
                'created': 'Создан',
                'inventory_checked': 'Склад проверен',
                'payment_processed': 'Оплачен',
                'customer_notified': 'Клиент уведомлен',
                'completed': 'Завершен',
                'failed': 'Ошибка',
                'cancelled': 'Отменен'
            };

            const translatedStatus = statusTranslations[order.status] || order.status;

            return `
                <div class="order_item">
                    <div class="order_header">
                        <span class="order_id">${order.id}</span>
                        <span class="order_status ${statusClass}">
                            ${statusIcon} ${translatedStatus.toUpperCase()}
                        </span>
                    </div>
                    <div class="order_details">
                        <div class="detail-item">
                            <span class="detail-label">Клиент</span>
                            <span class="detail-value">${order.customer_id}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Товар</span>
                            <span class="detail-value">${order.product_id}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Количество</span>
                            <span class="detail-value">${order.quantity}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Сумма</span>
                            <span class="detail-value">$${order.amount.toFixed(2)}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Создан</span>
                            <span class="detail-value">${new Date(order.created_at).toLocaleString('ru-RU')}</span>
                        </div>
                        <div class="detail-item">
                            <span class="detail-label">Обновлен</span>
                            <span class="detail-value">${new Date(order.updated_at).toLocaleString('ru-RU')}</span>
                        </div>
                        ${order.error_reason ? `
                        <div class="detail-item" style="grid-column: 1 / -1;">
                            <span class="detail-label">Причина ошибки</span>
                            <span class="detail-value" style="color: #e74c3c;">${order.error_reason}</span>
                        </div>
                        ` : ''}
                    </div>
                </div>
            `;
        }).join('');

        ordersDiv.innerHTML = ordersHTML;
    }

    displayMetrics(metrics) {
        const metricsDiv = document.getElementById('metricsResult') || this.createMetricsDiv();

        const statusBreakdown = Object.entries(metrics.status_breakdown)
            .map(([status, count]) => `<span class="metric-item">${status}: <strong>${count}</strong></span>`)
            .join('');

        metricsDiv.innerHTML = `
            <h3>Метрики системы</h3>
            <div class="metrics-content">
                <div class="metric-row">
                    <span class="metric-label">Всего заказов:</span>
                    <span class="metric-value">${metrics.total_orders}</span>
                </div>
                <div class="metric-row">
                    <span class="metric-label">Общая сумма:</span>
                    <span class="metric-value">$${metrics.total_amount.toFixed(2)}</span>
                </div>
                <div class="metric-row">
                    <span class="metric-label">Средняя сумма:</span>
                    <span class="metric-value">$${metrics.average_amount.toFixed(2)}</span>
                </div>
                <div class="metric-row">
                    <span class="metric-label">По статусам:</span>
                    <div class="status-breakdown">${statusBreakdown}</div>
                </div>
                <div class="metric-row">
                    <span class="metric-label">Последнее обновление:</span>
                    <span class="metric-value">${new Date(metrics.last_updated).toLocaleString('ru-RU')}</span>
                </div>
            </div>
        `;
    }

    createMetricsDiv() {
        // Создаем секцию метрик, если ее нет
        const metricsSection = document.createElement('section');
        metricsSection.className = 'card';
        metricsSection.innerHTML = '<h2>📊 Метрики системы</h2><div id="metricsResult"></div>';

        // Вставляем перед списком заказов
        const ordersSection = document.querySelector('.card:last-of-type');
        ordersSection.parentNode.insertBefore(metricsSection, ordersSection);

        return document.getElementById('metricsResult');
    }

    clearStatusResult() {
        document.getElementById('statusResult').innerHTML = '';
    }

    showNotification(message, type = 'info') {
        const notificationsDiv = document.getElementById('notifications');

        const notification = document.createElement('div');
        notification.className = `notification ${type}`;

        // Переводим типы уведомлений
        const typeTranslations = {
            'info': 'Информация',
            'success': 'Успех',
            'error': 'Ошибка',
            'warning': 'Внимание'
        };

        notification.innerHTML = `
            <strong>${typeTranslations[type]}:</strong> ${message}
        `;

        notificationsDiv.appendChild(notification);

        // Автоматически удаляем через 5 секунд
        setTimeout(() => {
            if (notification.parentNode) {
                notification.remove();
            }
        }, 5000);

        // Разрешаем удаление по клику
        notification.addEventListener('click', () => {
            notification.remove();
        });
    }

    startPeriodicUpdates() {
        // Автообновление списка заказов каждые 30 секунд
        setInterval(() => {
            this.loadAllOrders();
        }, 30000);

        // Автообновление статуса процесса, если ID процесса задан
        setInterval(() => {
            const workflowId = document.getElementById('workflowIdInput').value.trim();
            if (workflowId) {
                this.isManualStatusCheck = false;  // Автоматическая проверка
                this.checkWorkflowStatus();
            }
        }, 10000);
    }

    // Вспомогательный метод для копирования ID процесса в буфер обмена
    copyToClipboard(text) {
        navigator.clipboard.writeText(text).then(() => {
            this.showNotification('Скопировано в буфер обмена', 'success');
        }).catch(err => {
            console.error('Ошибка копирования: ', err);
            this.showNotification('Не удалось скопировать в буфер обмена', 'error');
        });
    }

    // Метод для форматирования валюты
    formatCurrency(amount) {
        return new Intl.NumberFormat('ru-RU', {
            style: 'currency',
            currency: 'USD'
        }).format(amount);
    }

    // Метод для форматирования относительного времени
    formatRelativeTime(date) {
        const now = new Date();
        const diffMs = now - new Date(date);
        const diffMins = Math.floor(diffMs / 60000);
        const diffHours = Math.floor(diffMins / 60);
        const diffDays = Math.floor(diffHours / 24);

        if (diffMins < 1) return 'Только что';
        if (diffMins < 60) return `${diffMins} минут назад`;
        if (diffHours < 24) return `${diffHours} часов назад`;
        return `${diffDays} дней назад`;
    }

    // Расширенная обработка ошибок
    handleError(error, context = 'Операция') {
        console.error(`Ошибка ${context}:`, error);

        let message = error.message || 'Произошла неизвестная ошибка';

        if (error.name === 'TypeError' && message.includes('fetch')) {
            message = 'Ошибка подключения к сети. Проверьте, что сервер запущен.';
        }

        this.showNotification(`${context} завершилась неудачно: ${message}`, 'error');
    }

    resetStatusTracking() {
        this.lastKnownStatus = null;
    }
}

// Инициализация приложения при загрузке DOM
document.addEventListener('DOMContentLoaded', () => {
    new OrderProcessingApp();
});