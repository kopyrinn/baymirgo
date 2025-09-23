# 📋 Основной FLOW с запросами в системе Baimir

## 🚀 1. Создание Request (Customer)

### API Endpoint:
```http
POST /api/v1/requests
Authorization: Bearer <customer_token>
Content-Type: application/json

{
  "machine_id": 1,
  "title": "Ремонт шпинделя CNC станка",
  "description": "Станок издает странные звуки при работе шпинделя",
  "priority": "high",
  "location": "Цех №1, станок А-15",
  "budget": 50000.00,
  "deadline": "2025-01-30T10:00:00Z",
  "attachments": ["photo1.jpg", "video1.mp4"]
}
```

### Что происходит:
1. **Валидация данных**: Проверка всех обязательных полей
2. **Проверка прав**: Только `customer` или `admin` могут создавать запросы
3. **Проверка машины**: Машина должна существовать и не быть архивной
4. **Создание запроса**: Статус автоматически устанавливается в `PENDING`

```go
// Create request entity
request := &entities.Request{
    CustomerID:  req.CustomerID,
    MachineID:   req.MachineID,
    Title:       strings.TrimSpace(req.Title),
    Description: strings.TrimSpace(req.Description),
    Status:      entities.RequestStatusPending,  // 👈 Начальный статус
    Priority:    req.Priority,
    Location:    strings.TrimSpace(req.Location),
    // ...
}
```

---

## 🔍 2. Просмотр запросов (Engineers)

### API Endpoint:
```http
GET /api/v1/requests?status=pending&priority=high&limit=20
Authorization: Bearer <engineer_token>
```

Engineers видят все запросы со статусом `PENDING` и могут фильтровать по:
- Приоритету
- Локации  
- Типу машины
- Дате создания

---

## 💰 3. Создание предложения (Engineer)

### API Endpoint:
```http
POST /api/v1/offers
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "request_id": 123,
  "price": 45000.00,
  "description": "Замена подшипников шпинделя, балансировка",
  "estimated_duration": 8,
  "start_date": "2025-01-25T09:00:00Z",
  "attachments": ["repair_plan.pdf"]
}
```

### Бизнес-правила:
- ✅ Один инженер может создать только **одно предложение** на запрос
- ✅ Предложение создается со статусом `PENDING`
- ✅ Цена должна быть больше 0

```go
// Check if engineer already has a pending offer for this request
for _, existingOffer := range existingOffers {
    if existingOffer.EngineerID == offer.EngineerID && existingOffer.Status == entities.OfferStatusPending {
        return nil, fmt.Errorf("engineer already has a pending offer for this request")
    }
}
```

---

## ⚖️ 4. Принятие решения (Customer)

Customer может:

### 4.1 Принять предложение:
```http
POST /api/v1/offers/456/accept
Authorization: Bearer <customer_token>
```

**Что происходит автоматически:**
1. ✅ Offer статус → `ACCEPTED`
2. 🔄 Request статус → `ACTIVE` 
3. ❌ Все остальные offers → `REJECTED`

```go
// Accept the offer
if err := uc.offerRepo.UpdateStatus(ctx, offerID, entities.OfferStatusAccepted); err != nil {
    return fmt.Errorf("failed to accept offer: %w", err)
}

// Reject all other pending offers for this request
if err := uc.offerRepo.RejectAllOtherOffers(ctx, offer.RequestID, offerID); err != nil {
    uc.logger.Errorf("Failed to reject other offers for request %d: %v", offer.RequestID, err)
}

// Update request status to active (work is starting)
if err := uc.requestRepo.UpdateStatus(ctx, offer.RequestID, entities.RequestStatusActive); err != nil {
    uc.logger.Errorf("Failed to update request status to active: %v", err)
}
```

### 4.2 Отклонить предложение:
```http
POST /api/v1/offers/456/reject
Authorization: Bearer <customer_token>
```

### 4.3 Отменить весь запрос:
```http
PUT /api/v1/requests/123/status
Authorization: Bearer <customer_token>

{
  "status": "cancelled"
}
```

---

## 🔧 5. Выполнение работы (Engineer)

После принятия предложения:

### 5.1 Общение через сообщения:
```http
POST /api/v1/messages
Authorization: Bearer <engineer_token>

{
  "request_id": 123,
  "receiver_id": 1,
  "content": "Начинаю работу завтра в 9:00",
  "attachments": ["schedule.pdf"]
}
```

### 5.2 Загрузка фото процесса:
```http
POST /api/v1/files
Authorization: Bearer <engineer_token>
Content-Type: multipart/form-data

file: repair_progress.jpg
entity_type: request
entity_id: 123
description: "Процесс замены подшипников"
```

---

## ✅ 6. Завершение работы

### 6.1 Engineer завершает запрос:
```http
PUT /api/v1/requests/123/status
Authorization: Bearer <engineer_token>

{
  "status": "completed"
}
```

### 6.2 Создание истории ремонта:
```http
POST /api/v1/repair-histories
Authorization: Bearer <engineer_token>

{
  "request_id": 123,
  "machine_id": 1,
  "problem_description": "Износ подшипников шпинделя",
  "solution_description": "Замена подшипников, балансировка шпинделя",
  "result": "success",
  "estimated_duration": 8,
  "actual_duration": 6
}
```

---

## 📊 Статусы и переходы

### Request Statuses:
- **`PENDING`** → `ACTIVE` (когда принято предложение)
- **`PENDING`** → `CANCELLED` (customer отменяет)
- **`PENDING`** → `REJECTED` (admin отклоняет)
- **`ACTIVE`** → `COMPLETED` (engineer завершает)
- **`ACTIVE`** → `CANCELLED` (customer отменяет)
- **`REJECTED`** → `PENDING` (admin переоткрывает)

### Offer Statuses:
- **`PENDING`** → `ACCEPTED` (customer принимает)
- **`PENDING`** → `REJECTED` (customer отклоняет)
- **`PENDING`** → `WITHDRAWN` (engineer отзывает)
- **`WITHDRAWN`** → `PENDING` (engineer переподает)

---

## 🔐 Права доступа

```go
// Business rules for status changes
switch newStatus {
case entities.RequestStatusActive:
    // Only engineers or admins can activate requests (when accepting an offer)
    if user.Role != "engineer" && user.Role != "admin" {
        return fmt.Errorf("only engineers can activate requests")
    }
case entities.RequestStatusCompleted:
    // Only engineers or admins can complete requests
    if user.Role != "engineer" && user.Role != "admin" {
        return fmt.Errorf("only engineers can complete requests")
    }
case entities.RequestStatusCancelled:
    // Customers can cancel their own requests, admins can cancel any
    if user.Role == "customer" && request.CustomerID != userID {
        return fmt.Errorf("customers can only cancel their own requests")
    }
```

| Действие | Customer | Engineer | Admin |
|----------|----------|----------|-------|
| Создать Request | ✅ | ❌ | ✅ |
| Создать Offer | ❌ | ✅ | ❌ |
| Принять Offer | ✅ (свой) | ❌ | ✅ |
| Завершить Request | ❌ | ✅ | ✅ |
| Отменить Request | ✅ (свой) | ❌ | ✅ |
| Отклонить Request | ❌ | ❌ | ✅ |

---

## 🎯 Ключевые особенности

1. **Атомарность операций**: При принятии offer автоматически обновляется статус request и отклоняются другие offers
2. **Валидация переходов**: Система проверяет возможность перехода между статусами
3. **Права доступа**: Строгий контроль кто может выполнять какие действия
4. **Аудит**: Все изменения логируются с указанием пользователя
5. **Файлы и сообщения**: Полная поддержка коммуникации и документооборота

Этот FLOW обеспечивает полный жизненный цикл запроса от создания до завершения с учетом всех бизнес-правил и ограничений безопасности.
