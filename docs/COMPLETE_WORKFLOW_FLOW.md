# 🔄 Полный Flow: От принятия предложения до завершения с feedback'ом

## 📋 **Обзор процесса:**

1. **Customer принимает предложение** → Offer статус `ACCEPTED`, Request статус `ACTIVE`
2. **Engineer выполняет работу** → Общение, загрузка фото процесса
3. **Engineer завершает работу** → Request статус `COMPLETED`
4. **Customer подтверждает услугу** → Подтверждение качества работы
5. **Engineer создает Repair History** → Документирование с feedback'ом

---

## 🎯 **Шаг 1: Customer принимает предложение**

### **API Endpoint:**
```http
POST /api/v1/offers/5/accept
Authorization: Bearer <customer_token>
```

### **Что происходит автоматически:**
- ✅ Offer ID=5 → статус `ACCEPTED`
- 🔄 Request → статус `ACTIVE` 
- ❌ Все остальные offers для этого request → `REJECTED`

### **Ответ:**
```json
{
  "message": "Offer accepted successfully"
}
```

### **Проверить результат:**
```bash
# Проверить статус предложения
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/offers/5"

# Проверить статус заявки
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9"
```

---

## 🔧 **Шаг 2: Engineer выполняет работу**

### **2.1 Общение с клиентом:**
```http
POST /api/v1/messages
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "request_id": 9,
  "receiver_id": 1,
  "content": "Начинаю работу завтра в 9:00. Подготовьте машину к ремонту.",
  "attachments": ["schedule.pdf"]
}
```

### **2.2 Загрузка фото процесса работы:**
```http
POST /api/v1/files
Authorization: Bearer <engineer_token>
Content-Type: multipart/form-data

file: repair_progress_1.jpg
entity_type: request
entity_id: 9
description: "Начало работы - демонтаж старых деталей"
```

```http
POST /api/v1/files
Authorization: Bearer <engineer_token>
Content-Type: multipart/form-data

file: repair_progress_2.jpg
entity_type: request
entity_id: 9
description: "Установка новых подшипников"
```

### **2.3 Дополнительное общение:**
```http
POST /api/v1/messages
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "request_id": 9,
  "receiver_id": 1,
  "content": "Работа выполнена на 80%. Завтра финальная настройка и тестирование.",
  "attachments": ["progress_report.pdf"]
}
```

---

## ✅ **Шаг 3: Engineer завершает работу**

### **API Endpoint:**
```http
PUT /api/v1/requests/9/status
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "status": "completed"
}
```

### **Ответ:**
```json
{
  "message": "Request status updated successfully"
}
```

### **Уведомление клиенту:**
```http
POST /api/v1/messages
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "request_id": 9,
  "receiver_id": 1,
  "content": "Ремонт завершен! Машина готова к работе. Пожалуйста, проверьте качество работы.",
  "attachments": ["final_report.pdf", "test_results.pdf"]
}
```

---

## 👍 **Шаг 4: Customer подтверждает оказанную услугу**

### **4.1 Customer проверяет работу и отправляет подтверждение:**
```http
POST /api/v1/messages
Authorization: Bearer <customer_token>
Content-Type: application/json

{
  "request_id": 9,
  "receiver_id": 12,
  "content": "Спасибо за качественную работу! Машина работает отлично. Подтверждаю выполнение услуги.",
  "attachments": []
}
```

### **4.2 Опционально - Customer может оставить отзыв через сообщения:**
```http
POST /api/v1/messages
Authorization: Bearer <customer_token>
Content-Type: application/json

{
  "request_id": 9,
  "receiver_id": 12,
  "content": "Оценка: 5/5 звезд. Работа выполнена профессионально, в срок. Рекомендую!",
  "attachments": []
}
```

---

## 📝 **Шаг 5: Engineer создает Repair History с feedback'ом**

### **API Endpoint:**
```http
POST /api/v1/repair-histories
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "request_id": 9,
  "machine_id": 8,
  "offer_id": 5,
  "title": "Замена подшипников шпинделя CNC станка",
  "description": "Полная замена изношенных подшипников шпинделя, балансировка, настройка и тестирование",
  "priority": "high",
  "start_date": "2025-09-25T06:02:00Z",
  "estimated_duration": 65,
  "actual_duration": 48,
  "cost": 300000,
  "parts_used": ["Подшипники NSK 7020", "Уплотнители", "Смазка Shell Gadus"],
  "work_performed": "1. Демонтаж старого шпинделя\n2. Замена подшипников\n3. Балансировка\n4. Сборка и настройка\n5. Тестирование",
  "issues": "Обнаружен дополнительный износ уплотнителей",
  "resolution": "Заменены все уплотнители, проведена дополнительная смазка",
  "quality_rating": 5,
  "customer_feedback": "Клиент очень доволен качеством работы. Машина работает тише и точнее чем раньше. Подтвердил выполнение услуги.",
  "attachments": [
    "repair/2025/09/23/9/before_repair.jpg",
    "repair/2025/09/23/9/during_repair.jpg", 
    "repair/2025/09/23/9/after_repair.jpg",
    "repair/2025/09/23/9/test_results.pdf"
  ]
}
```

### **Ответ:**
```json
{
  "repair_history": {
    "id": 15,
    "request_id": 9,
    "machine_id": 8,
    "engineer_id": 12,
    "customer_id": 1,
    "offer_id": 5,
    "title": "Замена подшипников шпинделя CNC станка",
    "description": "Полная замена изношенных подшипников шпинделя, балансировка, настройка и тестирование",
    "status": "in_progress",
    "priority": "high",
    "start_date": "2025-09-25T06:02:00Z",
    "end_date": null,
    "estimated_duration": 65,
    "actual_duration": 48,
    "cost": 300000,
    "parts_used": ["Подшипники NSK 7020", "Уплотнители", "Смазка Shell Gadus"],
    "work_performed": "1. Демонтаж старого шпинделя\n2. Замена подшипников\n3. Балансировка\n4. Сборка и настройка\n5. Тестирование",
    "issues": "Обнаружен дополнительный износ уплотнителей",
    "resolution": "Заменены все уплотнители, проведена дополнительная смазка",
    "quality_rating": 5,
    "customer_feedback": "Клиент очень доволен качеством работы. Машина работает тише и точнее чем раньше. Подтвердил выполнение услуги.",
    "attachments": [
      "repair/2025/09/23/9/before_repair.jpg",
      "repair/2025/09/23/9/during_repair.jpg", 
      "repair/2025/09/23/9/after_repair.jpg",
      "repair/2025/09/23/9/test_results.pdf"
    ],
    "created_at": "2025-09-23T22:15:00Z",
    "updated_at": "2025-09-23T22:15:00Z"
  }
}
```

---

## 🏁 **Шаг 6: Финальное завершение Repair History**

### **API Endpoint:**
```http
POST /api/v1/repair-histories/15/complete
Authorization: Bearer <engineer_token>
Content-Type: application/json

{
  "actual_duration": 48,
  "quality_rating": 5,
  "customer_feedback": "Отличная работа! Машина работает как новая. Спасибо за профессионализм!"
}
```

### **Ответ:**
```json
{
  "message": "Repair completed successfully"
}
```

---

## 📊 **Проверка финального состояния:**

### **1. Проверить статус заявки:**
```bash
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9"
```

**Ожидаемый результат:** `status: "completed"`

### **2. Проверить repair history:**
```bash
curl -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories/15"
```

**Ожидаемый результат:** `status: "completed"`, `end_date` установлена

### **3. Проверить все repair histories для машины:**
```bash
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories?machine_id=8"
```

---

## 🎯 **Итоговый результат:**

✅ **Request** → статус `COMPLETED`  
✅ **Offer** → статус `ACCEPTED`  
✅ **Repair History** → создана и завершена со статусом `COMPLETED`  
✅ **Customer feedback** → сохранен в repair history  
✅ **Файлы процесса** → прикреплены к repair history  
✅ **Коммуникация** → полная история сообщений сохранена  

**Весь цикл от принятия предложения до документирования завершен!** 🎉

---

## 🧪 **Тестовый скрипт для полного flow:**

```bash
#!/bin/bash
# Запуск: ./test_complete_workflow.sh

BASE_URL="http://localhost:8080/api/v1"

echo "🔄 Тестирование полного workflow от accept offer до repair history"
echo "================================================================"

# Предполагаем, что у нас есть:
# - CUSTOMER_TOKEN (ID=1)
# - ENGINEER_TOKEN (ID=12)
# - Offer ID=5 для Request ID=9

echo "1️⃣ Customer принимает предложение..."
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "$BASE_URL/offers/5/accept"

echo -e "\n2️⃣ Engineer отправляет сообщение о начале работы..."
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 1,
    "content": "Начинаю работу завтра в 9:00"
  }' \
  "$BASE_URL/messages"

echo -e "\n3️⃣ Engineer завершает заявку..."
curl -X PUT \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}' \
  "$BASE_URL/requests/9/status"

echo -e "\n4️⃣ Customer подтверждает услугу..."
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 12,
    "content": "Спасибо за качественную работу! Подтверждаю выполнение."
  }' \
  "$BASE_URL/messages"

echo -e "\n5️⃣ Engineer создает repair history с feedback..."
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "machine_id": 8,
    "offer_id": 5,
    "title": "Замена подшипников шпинделя",
    "description": "Полная замена подшипников",
    "priority": "high",
    "start_date": "2025-09-25T06:02:00Z",
    "estimated_duration": 65,
    "cost": 300000,
    "customer_feedback": "Отличная работа! Машина как новая!"
  }' \
  "$BASE_URL/repair-histories"

echo -e "\n✅ Workflow завершен!"
```
