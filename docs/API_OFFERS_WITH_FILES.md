# Create Offer with Files API - Создание предложений с файлами

Base URL: `http://localhost:8080/api/v1`

## Обзор

Этот API метод позволяет инженерам создавать предложения (offers) для запросов на ремонт с прикреплением файлов. Файлы могут включать фотографии, документы, сметы, схемы и другие материалы, необходимые для предложения.

## Аутентификация

Все запросы требуют JWT аутентификации через Bearer token:
```
Authorization: Bearer <access_token>
```

**Доступ**: Только инженеры (`engineer`) и администраторы (`admin`) могут создавать предложения.

---

## 📄 Создать предложение с файлами

**POST** `/offers/with-files`

Создает новое предложение для запроса на ремонт с возможностью прикрепления файлов.

### Заголовки запроса
```
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

### Параметры формы

| Поле | Тип | Обязательный | Описание | Ограничения |
|------|-----|--------------|----------|-------------|
| `request_id` | integer | ✅ | ID запроса на ремонт | Должен существовать и быть активным |
| `price` | number | ✅ | Стоимость работ | Минимум 0, максимум 1,000,000 |
| `description` | string | ✅ | Описание предложения | 10-2000 символов |
| `estimated_duration` | integer | ✅ | Время выполнения в часах | 1-8760 часов (1 год) |
| `start_date` | string | ❌ | Предполагаемая дата начала | Формат RFC3339 (ISO 8601) |
| `files` | file[] | ❌ | Прикрепляемые файлы | Максимум 100MB на файл |

### Поддерживаемые типы файлов

- **Изображения**: JPEG, PNG, GIF, WebP
- **Документы**: PDF, TXT, DOC, DOCX, XLS, XLSX

### Пример запроса

```bash
curl -X POST \
  -H "Authorization: Bearer <your_token>" \
  -F "request_id=5" \
  -F "price=150000" \
  -F "description=Замена аккумулятора и диагностика электрической системы. Включает стоимость нового аккумулятора и работы по установке." \
  -F "estimated_duration=4" \
  -F "start_date=2025-09-25T09:00:00Z" \
  -F "files=@estimate.pdf" \
  -F "files=@battery_photo.jpg" \
  "http://localhost:8080/api/v1/offers/with-files"
```

### Ответ 201 - Успех

```json
{
  "message": "Offer created successfully",
  "files_count": 2,
  "offer": {
    "id": 12,
    "request_id": 5,
    "engineer_id": 3,
    "price": 150000,
    "description": "Замена аккумулятора и диагностика электрической системы. Включает стоимость нового аккумулятора и работы по установке.",
    "status": "pending",
    "estimated_duration": 4,
    "start_date": "2025-09-25T09:00:00Z",
    "attachments": [
      "offer/2025/09/23/12/a1b2c3d4-e5f6-7890-abcd-ef1234567890.pdf",
      "offer/2025/09/23/12/b2c3d4e5-f6g7-8901-bcde-f23456789012.jpg"
    ],
    "created_at": "2025-09-23T06:15:30Z",
    "updated_at": "2025-09-23T06:15:30Z"
  },
  "uploaded_files": [
    {
      "id": 15,
      "original_name": "estimate.pdf",
      "storage_name": "a1b2c3d4-e5f6-7890-abcd-ef1234567890.pdf",
      "storage_path": "offer/2025/09/23/12/a1b2c3d4-e5f6-7890-abcd-ef1234567890.pdf",
      "mime_type": "application/pdf",
      "file_type": "document",
      "size": 245760,
      "status": "active",
      "uploader_id": 3,
      "entity_type": "offer",
      "entity_id": 12,
      "description": "Offer attachment",
      "tags": ["offer", "attachment"],
      "metadata": "{}",
      "created_at": "2025-09-23T06:15:30Z",
      "updated_at": "2025-09-23T06:15:30Z"
    },
    {
      "id": 16,
      "original_name": "battery_photo.jpg",
      "storage_name": "b2c3d4e5-f6g7-8901-bcde-f23456789012.jpg",
      "storage_path": "offer/2025/09/23/12/b2c3d4e5-f6g7-8901-bcde-f23456789012.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 1024000,
      "status": "active",
      "uploader_id": 3,
      "entity_type": "offer",
      "entity_id": 12,
      "description": "Offer attachment",
      "tags": ["offer", "attachment"],
      "metadata": "{}",
      "created_at": "2025-09-23T06:15:30Z",
      "updated_at": "2025-09-23T06:15:30Z"
    }
  ]
}
```

### Ответ 400 - Ошибка валидации

```json
{
  "success": false,
  "error": "request_id is required"
}
```

```json
{
  "success": false,
  "error": "description must be between 10 and 2000 characters"
}
```

```json
{
  "success": false,
  "error": "estimated_duration must be between 1 and 8760 hours"
}
```

```json
{
  "success": false,
  "error": "Invalid price format or negative price"
}
```

```json
{
  "success": false,
  "error": "Invalid start_date format. Use RFC3339 format"
}
```

### Ответ 403 - Доступ запрещен

```json
{
  "success": false,
  "error": "Only engineers can create offers"
}
```

### Ответ 413 - Файл слишком большой

```json
{
  "error": "file size exceeds 100MB limit"
}
```

### Ответ 415 - Неподдерживаемый тип файла

```json
{
  "error": "file type not allowed: application/x-executable"
}
```

---

## 🔐 Бизнес-правила

### Проверки при создании предложения

1. **Запрос должен существовать** и иметь статус `pending` или `active`
2. **Инженер не может создать дублирующее предложение** для того же запроса
3. **Только инженеры** могут создавать предложения
4. **Все обязательные поля** должны быть заполнены корректно

### Обработка файлов

- **Файлы загружаются последовательно** - если один файл не загрузится, остальные все равно будут обработаны
- **Пути к файлам автоматически добавляются** в поле `attachments` предложения
- **Файлы связываются с предложением** через `entity_type="offer"` и `entity_id`
- **Генерируются уникальные имена** для предотвращения конфликтов

---

## 📊 Структура данных

### Объект Offer

```json
{
  "id": "integer - ID предложения",
  "request_id": "integer - ID запроса на ремонт",
  "engineer_id": "integer - ID инженера",
  "price": "number - Стоимость работ",
  "description": "string - Описание предложения",
  "status": "string - Статус (pending, accepted, rejected, withdrawn)",
  "estimated_duration": "integer - Время выполнения в часах",
  "start_date": "string|null - Предполагаемая дата начала",
  "attachments": "array - Массив путей к прикрепленным файлам",
  "created_at": "string - Дата создания (ISO 8601)",
  "updated_at": "string - Дата обновления (ISO 8601)"
}
```

### Статусы предложений

- **pending**: Ожидает рассмотрения заказчиком
- **accepted**: Принято заказчиком
- **rejected**: Отклонено заказчиком
- **withdrawn**: Отозвано инженером

---

## 🧪 Примеры использования

### Простое предложение без файлов

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "request_id=5" \
  -F "price=75000" \
  -F "description=Быстрая диагностика и мелкий ремонт" \
  -F "estimated_duration=2" \
  "http://localhost:8080/api/v1/offers/with-files"
```

### Предложение с несколькими файлами

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "request_id=8" \
  -F "price=250000" \
  -F "description=Капитальный ремонт двигателя с заменой поршневой группы" \
  -F "estimated_duration=72" \
  -F "start_date=2025-10-01T08:00:00Z" \
  -F "files=@engine_estimate.pdf" \
  -F "files=@parts_catalog.pdf" \
  -F "files=@engine_photo1.jpg" \
  -F "files=@engine_photo2.jpg" \
  "http://localhost:8080/api/v1/offers/with-files"
```

### JavaScript пример

```javascript
const createOfferWithFiles = async (offerData, files, token) => {
  const formData = new FormData();
  
  // Добавляем данные предложения
  formData.append('request_id', offerData.request_id);
  formData.append('price', offerData.price);
  formData.append('description', offerData.description);
  formData.append('estimated_duration', offerData.estimated_duration);
  
  if (offerData.start_date) {
    formData.append('start_date', offerData.start_date);
  }
  
  // Добавляем файлы
  files.forEach(file => {
    formData.append('files', file);
  });

  try {
    const response = await fetch('http://localhost:8080/api/v1/offers/with-files', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`
      },
      body: formData
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const result = await response.json();
    return result;
  } catch (error) {
    console.error('Error creating offer:', error);
    throw error;
  }
};

// Использование
const offerData = {
  request_id: 5,
  price: 150000,
  description: 'Замена аккумулятора и диагностика',
  estimated_duration: 4,
  start_date: '2025-09-25T09:00:00Z'
};

const files = [
  document.getElementById('estimate-file').files[0],
  document.getElementById('photo-file').files[0]
];

createOfferWithFiles(offerData, files, 'your-jwt-token')
  .then(result => {
    console.log('Offer created:', result.offer);
    console.log('Files uploaded:', result.files_count);
  })
  .catch(error => console.error('Error:', error));
```

---

## 📝 Примечания

- **Файлы необязательны** - можно создать предложение без файлов
- **Частичная загрузка** - если некоторые файлы не загрузятся, предложение все равно будет создано
- **Автоматические теги** - файлы автоматически помечаются тегами "offer" и "attachment"
- **Безопасность** - проверяется тип файла и размер
- **Уникальные имена** - файлы сохраняются с UUID именами для предотвращения конфликтов

---

*Этот API метод обеспечивает полную функциональность создания предложений с файлами для инженеров, включая валидацию, безопасную загрузку файлов и автоматическое связывание с предложением.*
