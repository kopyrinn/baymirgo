# 🔄 Краткая сводка: Accept Offer → Repair History с Feedback

## 🎯 **Полный Flow в 6 шагах:**

### **1️⃣ Customer принимает предложение**
```bash
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/offers/5/accept"
```
**Результат:** Offer → `ACCEPTED`, Request → `ACTIVE`, остальные offers → `REJECTED`

---

### **2️⃣ Engineer общается и работает**
```bash
# Сообщение о начале
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 1,
    "content": "Начинаю работу завтра в 9:00"
  }' \
  "http://localhost:8080/api/v1/messages"

# Загрузка фото процесса
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "file=@repair_progress.jpg" \
  -F "entity_type=request" \
  -F "entity_id=9" \
  -F "description=Процесс ремонта" \
  "http://localhost:8080/api/v1/files"
```

---

### **3️⃣ Engineer завершает заявку**
```bash
curl -X PUT \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}' \
  "http://localhost:8080/api/v1/requests/9/status"
```
**Результат:** Request → `COMPLETED`

---

### **4️⃣ Customer подтверждает услугу**
```bash
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "receiver_id": 12,
    "content": "Спасибо за качественную работу! Подтверждаю выполнение услуги."
  }' \
  "http://localhost:8080/api/v1/messages"
```

---

### **5️⃣ Engineer создает Repair History с feedback**
```bash
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 9,
    "machine_id": 8,
    "offer_id": 5,
    "title": "Замена подшипников шпинделя CNC станка",
    "description": "Полная замена подшипников, балансировка, настройка",
    "priority": "high",
    "start_date": "2025-09-25T06:02:00Z",
    "estimated_duration": 65,
    "cost": 300000,
    "customer_feedback": "Клиент очень доволен качеством работы. Подтвердил выполнение услуги.",
    "parts_used": ["Подшипники NSK 7020", "Уплотнители"],
    "work_performed": "Демонтаж, замена подшипников, балансировка, тестирование",
    "attachments": ["repair/before.jpg", "repair/after.jpg"]
  }' \
  "http://localhost:8080/api/v1/repair-histories"
```
**Результат:** Repair History создана (например, с ID=15)

---

### **6️⃣ Engineer завершает Repair History**
```bash
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "actual_duration": 48,
    "quality_rating": 5,
    "customer_feedback": "Отличная работа! Машина работает как новая!"
  }' \
  "http://localhost:8080/api/v1/repair-histories/15/complete"
```
**Результат:** Repair History → `COMPLETED`, `end_date` установлена

---

## ✅ **Финальное состояние:**

- **Request ID=9** → статус `COMPLETED`
- **Offer ID=5** → статус `ACCEPTED`  
- **Repair History ID=15** → статус `COMPLETED` с customer feedback
- **Сообщения** → полная история коммуникации сохранена
- **Файлы** → фото процесса прикреплены к repair history

---

## 🔍 **Проверка результатов:**

```bash
# Статус заявки
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9"

# Статус предложения  
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/offers/5"

# Repair History
curl -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories/15"

# История сообщений
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/requests/9/messages"

# Все ремонты машины
curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/repair-histories?machine_id=8"
```

---

## 🎯 **Ключевые особенности:**

1. **Автоматические переходы статусов** при принятии предложения
2. **Полная коммуникация** через сообщения на всех этапах
3. **Документирование процесса** через загрузку файлов
4. **Customer feedback** сохраняется в repair history
5. **Завершение цикла** с полной документацией работы

**Весь workflow от принятия предложения до repair history с feedback готов!** 🎉
