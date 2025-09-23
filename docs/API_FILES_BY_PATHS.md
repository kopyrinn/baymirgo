# Files by Paths API - Метод для чтения файлов и фотографий

Base URL: `http://localhost:8080/api/v1`

## Обзор

Этот API метод позволяет получить информацию о файлах и их URL для просмотра по массиву путей хранения (storage paths). Это особенно полезно для получения файлов, прикрепленных к запросам на ремонт.

## Аутентификация

Все запросы требуют JWT аутентификации через Bearer token:
```
Authorization: Bearer <access_token>
```

---

## 📄 Получить файлы по путям

**POST** `/files/by-paths`

Получает информацию о файлах и их URL для просмотра по массиву путей хранения.

### Заголовки запроса
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

### Тело запроса

```json
{
  "paths": [
    "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
    "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG"
  ]
}
```

### Параметры

| Поле | Тип | Обязательный | Описание | Ограничения |
|------|-----|--------------|----------|-------------|
| `paths` | array | ✅ | Массив путей к файлам | Минимум 1, максимум 50 путей |

### Пример запроса

```bash
curl -X POST \
  -H "Authorization: Bearer <your_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "paths": [
      "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
      "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG"
    ]
  }' \
  "http://localhost:8080/api/v1/files/by-paths"
```

### Ответ 200 - Успех

```json
{
  "files": [
    {
      "file": {
        "id": 4,
        "original_name": "IMG_3288.PNG",
        "storage_name": "92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
        "storage_path": "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
        "mime_type": "image/jpeg",
        "file_type": "image",
        "size": 3140853,
        "status": "active",
        "uploader_id": 1,
        "entity_type": "request",
        "entity_id": 8,
        "description": "Request attachment",
        "tags": ["request", "attachment"],
        "metadata": "{}",
        "created_at": "2025-09-23T00:03:09Z",
        "updated_at": "2025-09-23T00:03:09Z"
      },
      "url": "https://minio.example.com/baimir/request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=..."
    },
    {
      "file": {
        "id": 5,
        "original_name": "screenshot.png",
        "storage_name": "3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG",
        "storage_path": "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG",
        "mime_type": "image/png",
        "file_type": "image",
        "size": 1245678,
        "status": "active",
        "uploader_id": 1,
        "entity_type": "request",
        "entity_id": 8,
        "description": "Request attachment",
        "tags": ["request", "attachment"],
        "metadata": "{}",
        "created_at": "2025-09-23T00:03:10Z",
        "updated_at": "2025-09-23T00:03:10Z"
      },
      "url": "https://minio.example.com/baimir/request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=..."
    }
  ],
  "count": 2
}
```

### Ответ 400 - Ошибка валидации

```json
{
  "error": "At least one file path is required"
}
```

```json
{
  "error": "Maximum 50 file paths allowed"
}
```

```json
{
  "error": "Invalid request body: Key: 'paths' Error:Field validation for 'paths' failed on the 'required' tag"
}
```

### Ответ 401 - Не авторизован

```json
{
  "error": "User not authenticated"
}
```

### Ответ 403 - Доступ запрещен

```json
{
  "error": "Access denied"
}
```

### Ответ 500 - Внутренняя ошибка сервера

```json
{
  "error": "Failed to get files by paths"
}
```

---

## 🔐 Контроль доступа

### Правила доступа

- **Клиенты**: Могут получать доступ к файлам, связанным с их собственными запросами
- **Инженеры**: Могут получать доступ к файлам всех запросов
- **Администраторы**: Полный доступ ко всем файлам

### Фильтрация по статусу

- Возвращаются только **активные** файлы (`status: "active"`)
- Архивированные, удаленные или поврежденные файлы исключаются

---

## 📊 Структура данных

### Объект FileWithURL

```json
{
  "file": {
    "id": "integer - ID файла",
    "original_name": "string - Оригинальное имя файла",
    "storage_name": "string - Имя файла в хранилище",
    "storage_path": "string - Путь к файлу в хранилище",
    "mime_type": "string - MIME тип файла",
    "file_type": "string - Тип файла (image, document, video, audio, other)",
    "size": "integer - Размер файла в байтах",
    "status": "string - Статус файла (active, archived, deleted, corrupted)",
    "uploader_id": "integer - ID пользователя, загрузившего файл",
    "entity_type": "string - Тип сущности (request, offer, message, etc.)",
    "entity_id": "integer - ID связанной сущности",
    "description": "string - Описание файла",
    "tags": "array - Теги файла",
    "metadata": "string - Дополнительные метаданные в JSON",
    "created_at": "string - Дата создания (ISO 8601)",
    "updated_at": "string - Дата обновления (ISO 8601)"
  },
  "url": "string - Presigned URL для доступа к файлу (действителен 1 час)"
}
```

### Типы файлов

- **image**: JPG, PNG, GIF, BMP, WEBP
- **document**: PDF, DOC, DOCX, TXT, RTF
- **video**: MP4, AVI, MOV, WMV
- **audio**: MP3, WAV, AAC, OGG
- **other**: Все остальные типы

---

## 🧪 Примеры использования

### Получение файлов запроса на ремонт

```bash
# Получить файлы, прикрепленные к запросу
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "paths": [
      "request/2025/09/23/7/dd521cd4-a5df-4080-a5d5-c632a9b68798.PNG"
    ]
  }' \
  "http://localhost:8080/api/v1/files/by-paths"
```

### Получение нескольких файлов

```bash
# Получить несколько файлов одновременно
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "paths": [
      "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
      "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG",
      "request/2025/09/23/8/manual.pdf"
    ]
  }' \
  "http://localhost:8080/api/v1/files/by-paths"
```

### JavaScript пример

```javascript
const getFilesByPaths = async (paths, token) => {
  try {
    const response = await fetch('http://localhost:8080/api/v1/files/by-paths', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ paths })
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const data = await response.json();
    return data.files;
  } catch (error) {
    console.error('Error fetching files:', error);
    throw error;
  }
};

// Использование
const filePaths = [
  "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
  "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG"
];

getFilesByPaths(filePaths, 'your-jwt-token')
  .then(files => {
    files.forEach(fileWithUrl => {
      console.log('File:', fileWithUrl.file.original_name);
      console.log('URL:', fileWithUrl.url);
      // Можно использовать URL для отображения изображения или скачивания файла
    });
  })
  .catch(error => console.error('Error:', error));
```

---

## 📝 Примечания

- **URL действителен 1 час** - Presigned URL генерируется с временем жизни 1 час
- **Максимум 50 путей** - За один запрос можно получить максимум 50 файлов
- **Только активные файлы** - Возвращаются только файлы со статусом "active"
- **Проверка доступа** - Каждый файл проверяется на права доступа пользователя
- **Безопасность** - Все URL подписаны и имеют ограниченное время жизни

---

*Этот API метод идеально подходит для получения файлов и фотографий, прикрепленных к запросам на ремонт, с автоматической генерацией безопасных URL для просмотра.*
