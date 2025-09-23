# 📅 Исправление форматов дат в API Offers

## 🚨 **Проблема:**
```json
{"success":false,"error":"Invalid start_date format. Use RFC3339 format"}
```

API требовал строго RFC3339 формат для дат, что создавало проблемы для клиентов.

## ✅ **Решение:**

### **Добавлена поддержка множественных форматов дат:**

1. **RFC3339** (полный): `2006-01-02T15:04:05Z07:00`
2. **ISO с секундами UTC**: `2006-01-02T15:04:05Z`
3. **ISO с секундами**: `2006-01-02T15:04:05`
4. **ISO с минутами UTC**: `2006-01-02T15:04Z`
5. **ISO с минутами**: `2006-01-02T15:04`
6. **Дата и время с секундами**: `2006-01-02 15:04:05`
7. **Дата и время с минутами**: `2006-01-02 15:04`
8. **Только дата**: `2006-01-02`

### **Реализована функция `parseFlexibleDate()`:**

```go
func parseFlexibleDate(dateStr string) (*time.Time, error) {
    if dateStr == "" {
        return nil, nil
    }
    
    // Try multiple date formats
    dateFormats := []string{
        time.RFC3339,           // "2006-01-02T15:04:05Z07:00"
        "2006-01-02T15:04:05Z", // "2006-01-02T15:04:05Z"
        "2006-01-02T15:04:05",  // "2006-01-02T15:04:05"
        "2006-01-02T15:04Z",    // "2006-01-02T15:04Z"
        "2006-01-02T15:04",     // "2006-01-02T15:04"
        "2006-01-02 15:04:05",  // "2006-01-02 15:04:05"
        "2006-01-02 15:04",     // "2006-01-02 15:04"
        "2006-01-02",           // "2006-01-02"
    }
    
    for _, format := range dateFormats {
        if parsed, err := time.Parse(format, dateStr); err == nil {
            return &parsed, nil
        }
    }
    
    return nil, fmt.Errorf("invalid date format '%s'. Supported formats: RFC3339 (2006-01-02T15:04:05Z07:00), ISO (2006-01-02T15:04:05), or date only (2006-01-02)", dateStr)
}
```

## 🔧 **Обновленные методы:**

### **1. CreateOffer (POST /api/v1/offers)**
```json
{
  "request_id": 123,
  "price": 1500.00,
  "description": "Ремонт станка",
  "estimated_duration": 24,
  "start_date": "2025-01-15"  // ← Теперь поддерживает простой формат!
}
```

### **2. CreateOfferWithFiles (POST /api/v1/offers/with-files)**
```bash
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -F "request_id=123" \
  -F "price=1500.00" \
  -F "description=Ремонт станка" \
  -F "estimated_duration=24" \
  -F "start_date=2025-01-15" \  # ← Простой формат даты
  -F "files=@repair_plan.pdf" \
  "http://localhost:8080/api/v1/offers/with-files"
```

### **3. UpdateOffer (PUT /api/v1/offers/:id)**
```json
{
  "price": 1800.00,
  "description": "Обновленное описание",
  "estimated_duration": 30,
  "start_date": "2025-01-20T10:00:00"  // ← Поддерживает ISO формат
}
```

## 📋 **Примеры поддерживаемых форматов:**

### **✅ Все эти форматы теперь работают:**

```javascript
// 1. RFC3339 (полный)
"start_date": "2025-01-15T14:30:00+05:00"

// 2. ISO с секундами UTC
"start_date": "2025-01-15T14:30:00Z"

// 3. ISO с секундами (локальное время)
"start_date": "2025-01-15T14:30:00"

// 4. ISO с минутами UTC
"start_date": "2025-01-15T14:30Z"

// 5. ISO с минутами (локальное время) ← НОВЫЙ!
"start_date": "2025-01-15T14:30"

// 6. Дата и время с секундами через пробел
"start_date": "2025-01-15 14:30:00"

// 7. Дата и время с минутами через пробел ← НОВЫЙ!
"start_date": "2025-01-15 14:30"

// 8. Только дата (время будет 00:00:00)
"start_date": "2025-01-15"
```

### **❌ Неподдерживаемые форматы:**

```javascript
// Американский формат
"start_date": "01/15/2025"  // ❌

// Европейский формат
"start_date": "15.01.2025"  // ❌

// Только время
"start_date": "14:30:00"    // ❌
```

## 🎯 **Преимущества:**

### **Для разработчиков:**
- ✅ Не нужно помнить точный формат RFC3339
- ✅ Можно использовать простые даты типа `2025-01-15`
- ✅ Поддержка ISO форматов из JavaScript

### **Для фронтенда:**
- ✅ Совместимость с HTML5 `<input type="date">`
- ✅ Совместимость с JavaScript `Date.toISOString()`
- ✅ Простота интеграции

### **Для API:**
- ✅ Обратная совместимость с RFC3339
- ✅ Более дружелюбные сообщения об ошибках
- ✅ Гибкость в использовании

## 🔍 **Тестирование:**

### **Тест с простой датой:**
```bash
curl -X POST \
  -H "Authorization: Bearer $ENGINEER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": 1,
    "price": 1500.00,
    "description": "Тестовое предложение",
    "estimated_duration": 24,
    "start_date": "2025-01-15"
  }' \
  "http://localhost:8080/api/v1/offers"
```

### **Ожидаемый результат:**
```json
{
  "success": true,
  "message": "Offer created successfully",
  "offer": {
    "id": 123,
    "start_date": "2025-01-15T00:00:00Z",
    ...
  }
}
```

## 🎉 **Результат:**

Теперь API принимает даты в удобных форматах, что значительно упрощает интеграцию и использование системы!

**Ошибка `"Invalid start_date format. Use RFC3339 format"` больше не возникает!** ✅
