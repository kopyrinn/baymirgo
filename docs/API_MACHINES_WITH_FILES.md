# API: Создание машин с файлами

## 📋 Обзор

Этот документ описывает API endpoint для создания машин с прикрепленными файлами и изображениями.

## 🔗 Endpoint

```
POST /api/v1/machines/with-files
```

## 🔐 Авторизация

Требуется JWT токен в заголовке `Authorization: Bearer <token>`.

**Доступ:**
- ✅ **Admin** - полный доступ
- ✅ **Engineer** - может создавать машины
- ❌ **Customer** - нет доступа

## 📤 Запрос

### Content-Type
```
multipart/form-data
```

### Обязательные поля

| Поле | Тип | Описание | Пример |
|------|-----|----------|---------|
| `manufacturer` | string | Производитель | "Siemens" |
| `country` | string | Страна производства | "Germany" |
| `model` | string | Модель | "SINUMERIK 840D" |
| `year` | integer | Год выпуска | 2020 |
| `serial_number` | string | Серийный номер | "SN123456789" |

### Необязательные поля

| Поле | Тип | Описание | Пример |
|------|-----|----------|---------|
| `description` | string | Описание машины | "CNC станок для высокоточной обработки" |
| `files` | file[] | Массив файлов | Фотографии, документы, схемы |

### Поддерживаемые типы файлов

- **Изображения:** JPEG, PNG, GIF, WebP
- **Документы:** PDF, DOC, DOCX, XLS, XLSX, TXT
- **Видео:** MP4, AVI, QuickTime

**Ограничения:**
- Максимальный размер файла: 100MB
- Максимальный размер формы: 100MB

## 📥 Ответ

### Успешный ответ (201 Created)

```json
{
  "message": "Machine created successfully",
  "files_count": 3,
  "machine": {
    "id": 15,
    "manufacturer": "Siemens",
    "country": "Germany", 
    "model": "SINUMERIK 840D",
    "year": 2020,
    "description": "CNC станок для высокоточной обработки",
    "serial_number": "SN123456789",
    "attachments": [
      "machine/2025/09/23/15/machine_photo1.jpg",
      "machine/2025/09/23/15/technical_specs.pdf",
      "machine/2025/09/23/15/wiring_diagram.pdf"
    ],
    "archived": false,
    "created_at": "2025-09-23T08:15:30Z",
    "updated_at": "2025-09-23T08:15:30Z"
  },
  "uploaded_files": [
    {
      "id": 45,
      "original_name": "machine_photo1.jpg",
      "storage_name": "a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg",
      "storage_path": "machine/2025/09/23/15/a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 2048576,
      "status": "active",
      "uploader_id": 2,
      "entity_type": "machine",
      "entity_id": 15,
      "description": "Machine attachment",
      "tags": ["machine", "attachment"],
      "created_at": "2025-09-23T08:15:30Z"
    }
  ]
}
```

### Ошибки

#### 400 Bad Request
```json
{
  "success": false,
  "error": "manufacturer is required"
}
```

#### 403 Forbidden
```json
{
  "success": false,
  "error": "Only administrators and engineers can create machines"
}
```

#### 413 Payload Too Large
```json
{
  "success": false,
  "error": "file size exceeds 100MB limit"
}
```

#### 415 Unsupported Media Type
```json
{
  "success": false,
  "error": "file type not allowed: application/x-executable"
}
```

## 📝 Примеры использования

### Базовый пример (только обязательные поля)

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "manufacturer=Siemens" \
  -F "country=Germany" \
  -F "model=SINUMERIK 840D" \
  -F "year=2020" \
  -F "serial_number=SN123456789" \
  "http://localhost:8080/api/v1/machines/with-files"
```

### Полный пример с файлами

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "manufacturer=Siemens" \
  -F "country=Germany" \
  -F "model=SINUMERIK 840D" \
  -F "year=2020" \
  -F "serial_number=SN123456789" \
  -F "description=CNC станок для высокоточной обработки металлов" \
  -F "files=@machine_photo1.jpg" \
  -F "files=@machine_photo2.jpg" \
  -F "files=@technical_specs.pdf" \
  -F "files=@wiring_diagram.pdf" \
  "http://localhost:8080/api/v1/machines/with-files"
```

### JavaScript пример

```javascript
const formData = new FormData();
formData.append('manufacturer', 'Siemens');
formData.append('country', 'Germany');
formData.append('model', 'SINUMERIK 840D');
formData.append('year', '2020');
formData.append('serial_number', 'SN123456789');
formData.append('description', 'CNC станок для высокоточной обработки');

// Добавляем файлы
const photoFile = document.getElementById('photo').files[0];
const specFile = document.getElementById('specs').files[0];
formData.append('files', photoFile);
formData.append('files', specFile);

fetch('/api/v1/machines/with-files', {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`
  },
  body: formData
})
.then(response => response.json())
.then(data => console.log(data));
```

## 🔄 Workflow

1. **Создание машины** - сначала создается запись машины в базе данных
2. **Загрузка файлов** - каждый файл загружается в Minio хранилище
3. **Обновление attachments** - пути к файлам добавляются в поле `attachments` машины
4. **Возврат результата** - возвращается созданная машина с информацией о загруженных файлах

## 🔗 Связанные endpoints

- `GET /api/v1/machines/:id` - получить машину по ID
- `GET /api/v1/files/serve/{path}` - прямая отдача файлов
- `POST /api/v1/files/by-paths` - получить метаданные файлов по путям

## 📊 Особенности

- **Частичная загрузка:** Если некоторые файлы не удалось загрузить, машина все равно создается
- **Автоматическая категоризация:** Файлы автоматически помечаются тегами "machine" и "attachment"
- **Уникальные имена:** Каждый файл получает уникальное имя для избежания конфликтов
- **Структурированное хранение:** Файлы сохраняются в папке `machine/YYYY/MM/DD/machine_id/`

## 🛡️ Безопасность

- Проверка типов файлов по MIME-type
- Ограничение размера файлов (100MB)
- Проверка прав доступа пользователя
- Валидация всех входных данных
