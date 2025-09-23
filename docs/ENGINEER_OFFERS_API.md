# Engineer Offers API Documentation

## 📋 Обзор

API для получения офферов инженера. Предоставляет два основных endpoint'а для доступа к предложениям инженеров с соответствующим контролем доступа.

## 🔐 Права доступа

| Роль | Свои офферы | Чужие офферы | Описание |
|------|-------------|--------------|----------|
| **Engineer** | ✅ Полный доступ | ❌ Запрещено | Может видеть только свои предложения |
| **Admin** | ✅ Полный доступ | ✅ Полный доступ | Может видеть предложения любого инженера |
| **Customer** | ❌ Запрещено | ❌ Запрещено | Не может напрямую просматривать офферы инженеров |

---

## 🚀 Endpoints

### 1. Получить мои офферы (текущего инженера)

**GET** `/api/v1/offers/my`

Возвращает все офферы текущего авторизованного инженера с группировкой по статусам.

#### Request Headers:
```
Authorization: Bearer <engineer_token>
```

#### Response 200 - Success:
```json
{
  "offers": [
    {
      "id": 1,
      "request_id": 2,
      "engineer_id": 13,
      "price": 35000,
      "description": "Замена подшипников шпинделя, балансировка, тестирование",
      "status": "accepted",
      "estimated_duration": 6,
      "start_date": "2025-09-25T09:00:00Z",
      "attachments": ["repair_plan.pdf", "parts_list.xlsx"],
      "created_at": "2025-09-22T20:38:43.945636Z",
      "updated_at": "2025-09-22T20:40:17.313092Z"
    }
  ],
  "offers_by_status": {
    "pending": [...],
    "accepted": [...],
    "rejected": [...],
    "withdrawn": [...]
  },
  "total_count": 1,
  "engineer_id": 13
}
```

#### Response 403 - Forbidden:
```json
{
  "success": false,
  "error": "Only engineers can access this endpoint"
}
```

---

### 2. Получить офферы конкретного инженера

**GET** `/api/v1/engineers/{engineer_id}/offers`

Возвращает все офферы указанного инженера. Доступно только для самого инженера или администратора.

#### Path Parameters:
- `engineer_id` (integer, required): ID инженера

#### Request Headers:
```
Authorization: Bearer <token>
```

#### Response 200 - Success:
```json
{
  "offers": [
    {
      "id": 1,
      "request_id": 2,
      "engineer_id": 13,
      "price": 35000,
      "description": "Замена подшипников шпинделя, балансировка, тестирование",
      "status": "accepted",
      "estimated_duration": 6,
      "start_date": "2025-09-25T09:00:00Z",
      "attachments": ["repair_plan.pdf", "parts_list.xlsx"],
      "created_at": "2025-09-22T20:38:43.945636Z",
      "updated_at": "2025-09-22T20:40:17.313092Z"
    }
  ],
  "engineer_id": 13,
  "count": 1
}
```

#### Response 400 - Bad Request:
```json
{
  "success": false,
  "error": "Invalid engineer ID"
}
```

#### Response 403 - Forbidden:
```json
{
  "success": false,
  "error": "Access denied"
}
```

---

## 📊 Структура Offer

```json
{
  "id": 1,                                    // Уникальный ID оффера
  "request_id": 2,                           // ID запроса на ремонт
  "engineer_id": 13,                         // ID инженера
  "price": 35000,                            // Цена в тенге
  "description": "Описание работ...",         // Подробное описание
  "status": "pending|accepted|rejected|withdrawn", // Статус оффера
  "estimated_duration": 6,                   // Оценочное время в часах
  "start_date": "2025-09-25T09:00:00Z",     // Предполагаемая дата начала
  "attachments": ["file1.pdf", "file2.jpg"], // Прикрепленные файлы
  "created_at": "2025-09-22T20:38:43Z",     // Дата создания
  "updated_at": "2025-09-22T20:40:17Z"      // Дата обновления
}
```

---

## 🎯 Примеры использования

### Инженер получает свои офферы:
```bash
curl -X GET http://localhost:8080/api/v1/offers/my \
  -H "Authorization: Bearer <engineer_token>"
```

### Администратор получает офферы конкретного инженера:
```bash
curl -X GET http://localhost:8080/api/v1/engineers/13/offers \
  -H "Authorization: Bearer <admin_token>"
```

### Инженер получает свои офферы по ID:
```bash
curl -X GET http://localhost:8080/api/v1/engineers/13/offers \
  -H "Authorization: Bearer <engineer_token>"
```

---

## ⚡ Особенности

1. **Группировка по статусам**: Endpoint `/offers/my` возвращает дополнительную группировку `offers_by_status` для удобного отображения в UI

2. **Контроль доступа**: Строгая проверка прав - инженеры видят только свои офферы, администраторы - любые

3. **Валидация ID**: Проверка корректности `engineer_id` в URL параметрах

4. **Полная информация**: Возвращаются все поля оффера включая attachments и временные метки

5. **Счетчики**: Каждый ответ содержит количество найденных офферов

---

## 🔄 Связанные endpoints

- `GET /api/v1/offers` - Список всех офферов с фильтрацией
- `GET /api/v1/requests/{id}/offers` - Офферы для конкретного запроса  
- `POST /api/v1/offers` - Создание нового оффера
- `POST /api/v1/offers/{id}/accept` - Принятие оффера
- `POST /api/v1/offers/{id}/reject` - Отклонение оффера
