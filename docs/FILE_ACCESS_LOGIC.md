# 🔐 Логика доступа к файлам в системе Baimir

## 🎯 **Проблема и решение**

### **Проблема:**
- Customer создает Request с файлами (фото поломки, документы)
- Engineer должен видеть эти файлы для создания предложения
- Но система не давала Engineer'у доступ к файлам Request'а

### **Решение:**
Реализована правильная бизнес-логика доступа к файлам по типам сущностей.

## 📋 **Матрица доступа к файлам**

### **1. Machine Files (Файлы машин)**
| Роль | Доступ | Логика |
|------|--------|--------|
| **Customer** | ✅ Только свои машины | `machine.OwnerID == userID` |
| **Engineer** | ✅ Все машины | Нужно для создания предложений |
| **Admin** | ✅ Все файлы | Полный доступ |

### **2. Request Files (Файлы заявок) - КЛЮЧЕВАЯ ЛОГИКА**
| Роль | Доступ | Логика |
|------|--------|--------|
| **Customer** | ✅ Только свои заявки | `request.CustomerID == userID` |
| **Engineer** | ✅ **ВСЕ заявки** | **Должен видеть файлы для создания предложений!** |
| **Admin** | ✅ Все файлы | Полный доступ |

### **3. Offer Files (Файлы предложений)**
| Роль | Доступ | Логика |
|------|--------|--------|
| **Customer** | ✅ Предложения на свои заявки | Через `request.CustomerID == userID` |
| **Engineer** | ✅ Только свои предложения | `offer.EngineerID == userID` |
| **Admin** | ✅ Все файлы | Полный доступ |

### **4. Repair History Files (Файлы истории ремонтов)**
| Роль | Доступ | Логика |
|------|--------|--------|
| **Customer** | ✅ История своих машин | Через владение машиной |
| **Engineer** | ✅ История своих ремонтов | Через участие в ремонте |
| **Admin** | ✅ Все файлы | Полный доступ |

## 🔄 **Бизнес-процесс доступа к файлам Request'а:**

```
1. Customer создает Request с файлами поломки
   ↓
2. Engineer видит Request в списке заявок
   ↓
3. Engineer МОЖЕТ ПРОСМАТРИВАТЬ файлы Request'а
   ↓
4. Engineer создает Offer на основе увиденных файлов
   ↓
5. Customer видит Offer и файлы Engineer'а
```

## 🛠️ **Техническая реализация**

### **Метод `canAccessFile` в FileUseCase:**

```go
switch file.EntityType {
case "request":
    return uc.canAccessRequestFiles(file.EntityID, userID, userRole)
}
```

### **Метод `canAccessRequestFiles`:**

```go
func (uc *FileUseCaseImpl) canAccessRequestFiles(entityID *int64, userID int64, userRole string) bool {
    // Admin can access all request files
    if userRole == "admin" {
        return true
    }

    // Get request to check ownership and access
    request, err := uc.requestRepo.GetByID(context.Background(), *entityID)
    if err != nil || request == nil {
        return false
    }

    // Customer can access their own request files
    if userRole == "customer" {
        return request.CustomerID == userID
    }

    // Engineer can access request files to create offers
    if userRole == "engineer" {
        return true  // ← КЛЮЧЕВАЯ СТРОКА!
    }

    return false
}
```

## 🎯 **Примеры использования**

### **1. Customer загружает файлы в Request:**
```bash
curl -X POST \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -F "machine_id=123" \
  -F "description=Станок не работает" \
  -F "files=@broken_machine.jpg" \
  -F "files=@error_log.txt" \
  "http://localhost:8080/api/v1/requests/with-files"
```

### **2. Engineer просматривает файлы Request'а:**
```bash
curl -H "Authorization: Bearer $ENGINEER_TOKEN" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/broken_machine.jpg"
```
**Результат:** ✅ **Engineer получает доступ к файлу!**

### **3. Customer другого Request'а пытается посмотреть:**
```bash
curl -H "Authorization: Bearer $OTHER_CUSTOMER_TOKEN" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/broken_machine.jpg"
```
**Результат:** ❌ **403 Forbidden - Access denied**

## 🚀 **Преимущества новой логики:**

### ✅ **Для Engineer'ов:**
- Могут видеть все файлы Request'ов
- Могут создавать качественные предложения
- Понимают масштаб проблемы по фотографиям

### ✅ **Для Customer'ов:**
- Их файлы видят только нужные люди
- Engineer'ы могут дать точную оценку
- Безопасность: другие Customer'ы не видят файлы

### ✅ **Для системы:**
- Правильный бизнес-процесс
- Безопасность данных
- Эффективное взаимодействие

## 🔧 **Endpoint для доступа к файлам:**

```
GET /api/v1/files/serve/{path}
```

**Логика проверки:**
1. Извлекается путь к файлу
2. Находится файл в базе данных
3. Определяется тип сущности (`request`, `machine`, etc.)
4. Вызывается соответствующий метод проверки доступа
5. Если доступ разрешен - файл отдается
6. Если доступ запрещен - 403 Forbidden

## 🎉 **Результат:**

Теперь Engineer'ы могут видеть файлы Request'ов и создавать качественные предложения, а система остается безопасной для всех участников!
