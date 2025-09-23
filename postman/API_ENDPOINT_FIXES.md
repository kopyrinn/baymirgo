# 🔧 API Endpoint Fixes - Baimir Platform

## ❌ Обнаруженная проблема

### Проблемный запрос:
```
GET /api/v1/users/profile?id=1
```

### Ответ:
```json
{
    "success": false,
    "error": "Invalid user ID"
}
```

## 🔍 Анализ проблемы

### Причина ошибки:
1. **Маршрут `/api/v1/users/profile` не существует в API**
2. **Gin Framework интерпретирует `profile` как параметр `:id` в маршруте `/api/v1/users/:id`**
3. **Функция `GetUser` пытается преобразовать строку "profile" в число**
4. **`strconv.ParseInt("profile", 10, 64)` возвращает ошибку**
5. **Возвращается ошибка "Invalid user ID"**

### Код, вызывающий ошибку:
```go
// internal/handlers/user.go:92-98
userID, err = strconv.ParseInt(idStr, 10, 64)
if err != nil {
    c.JSON(http.StatusBadRequest, Response{Success: false,
        Error: "Invalid user ID",
    })
    return
}
```

## ✅ Правильные endpoints

### 1. Получение профиля текущего пользователя
```
GET /api/v1/profile
Authorization: Bearer {access_token}
```

**Ответ:**
```json
{
  "user": {
    "id": 3,
    "name": "Test",
    "surname": "User",
    "email": "test@example.com",
    "phone": "+77771234567",
    "role": "customer",
    "created_at": "2025-09-21T16:56:08.152832Z"
  }
}
```

### 2. Получение пользователя по ID
```
GET /api/v1/users/{id}
Authorization: Bearer {access_token}
```

**Ограничения:**
- Пользователи могут получать только свой профиль
- Администраторы могут получать любой профиль

### 3. Альтернативный способ получения своего профиля
```
GET /api/v1/users/me
Authorization: Bearer {access_token}
```

## 🔧 Исправления в Postman коллекции

### Исправленные endpoints:

#### ❌ Было:
```
GET {{base_url}}/api/v1/users/profile
```

#### ✅ Стало:
```
GET {{base_url}}/api/v1/profile
```

#### ❌ Было:
```
PUT {{base_url}}/api/v1/users/profile
```

#### ✅ Стало:
```
PUT {{base_url}}/api/v1/users/me
```

## 📋 Актуальная структура User API

### Authentication endpoints:
- `POST /api/v1/auth/register` - Регистрация
- `POST /api/v1/auth/login` - Вход
- `POST /api/v1/auth/refresh` - Обновление токена
- `POST /api/v1/auth/logout` - Выход

### Profile endpoints:
- `GET /api/v1/profile` - Получение профиля текущего пользователя

### User management endpoints:
- `POST /api/v1/users` - Создание пользователя (только админ)
- `GET /api/v1/users` - Список пользователей (только админ)
- `GET /api/v1/users/:id` - Получение пользователя по ID
- `PUT /api/v1/users/:id` - Обновление пользователя
- `DELETE /api/v1/users/:id` - Удаление пользователя (только админ)
- `POST /api/v1/users/:id/change-password` - Смена пароля

### Специальные значения параметра :id:
- `me` - Текущий пользователь (например: `/api/v1/users/me`)

## 🧪 Тестирование исправлений

### Создание тестового пользователя:
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"name":"Test","surname":"User","email":"test@example.com","password":"SecurePass123!","phone":"+77771234567","role":"customer"}' \
  "http://localhost:8080/api/v1/auth/register"
```

### Получение профиля (правильный способ):
```bash
curl -H "Authorization: Bearer {token}" \
  "http://localhost:8080/api/v1/profile"
```

### Получение пользователя по ID:
```bash
curl -H "Authorization: Bearer {token}" \
  "http://localhost:8080/api/v1/users/3"
```

### Получение своего профиля через users/me:
```bash
curl -H "Authorization: Bearer {token}" \
  "http://localhost:8080/api/v1/users/me"
```

## 🔒 Права доступа

### Обычные пользователи могут:
- Получать свой профиль (`/profile`, `/users/me`, `/users/{own_id}`)
- Обновлять свой профиль (`/users/me`, `/users/{own_id}`)
- Менять свой пароль (`/users/me/change-password`)

### Администраторы могут:
- Все операции обычных пользователей
- Создавать пользователей (`POST /users`)
- Получать список всех пользователей (`GET /users`)
- Получать профили любых пользователей (`GET /users/{any_id}`)
- Удалять пользователей (`DELETE /users/{id}`)
- Менять роли пользователей

## 📝 Рекомендации

1. **Используйте `/api/v1/profile`** для получения профиля текущего пользователя
2. **Используйте `/api/v1/users/me`** для обновления своего профиля
3. **Используйте `/api/v1/users/{id}`** только для получения конкретного пользователя по ID
4. **Всегда проверяйте права доступа** перед выполнением операций
5. **Используйте правильные HTTP методы** (GET для получения, PUT для обновления)

## ✅ Статус исправлений

- [x] Исправлен endpoint получения профиля в Postman коллекции
- [x] Исправлен endpoint обновления профиля в Postman коллекции
- [x] Обновлена документация с правильными endpoints
- [x] Добавлены примеры тестирования
- [x] Описаны права доступа для каждого endpoint

Все исправления применены к файлу `Baimir_API_Collection.json`.
