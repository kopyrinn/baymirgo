# Direct File Serving API - Прямая отдача файлов

Base URL: `http://localhost:8080/api/v1`

## Обзор

Этот API метод позволяет получать файлы напрямую по их пути хранения без необходимости получения presigned URL. Файл возвращается непосредственно в HTTP ответе, что идеально подходит для отображения изображений, видео и документов в браузере.

## Аутентификация

Все запросы требуют JWT аутентификации через Bearer token:
```
Authorization: Bearer <access_token>
```

---

## 📄 Получить файл напрямую

**GET** `/files/serve/{path}`

Возвращает содержимое файла напрямую по его пути хранения.

### Заголовки запроса
```
Authorization: Bearer <access_token>
```

### Параметры URL

| Параметр | Тип | Описание | Пример |
|----------|-----|----------|---------|
| `path` | string | Путь к файлу в хранилище | `request/2025/09/23/8/file.jpg` |

**Примечание**: Путь должен быть URL-encoded если содержит специальные символы.

### Примеры запросов

#### Получение изображения
```bash
curl -H "Authorization: Bearer <your_token>" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG"
```

#### Получение PDF документа
```bash
curl -H "Authorization: Bearer <your_token>" \
  "http://localhost:8080/api/v1/files/serve/offer/2025/09/23/12/estimate.pdf"
```

#### Получение видео файла
```bash
curl -H "Authorization: Bearer <your_token>" \
  "http://localhost:8080/api/v1/files/serve/request/2025/09/23/15/repair_video.mp4"
```

### Ответ 200 - Успех

**Заголовки ответа:**
```
Content-Type: image/jpeg (или соответствующий MIME тип)
Content-Length: 1024000
Content-Disposition: inline; filename="original_filename.jpg"
Cache-Control: public, max-age=3600
ETag: "123-1695456789"
```

**Тело ответа:** Бинарное содержимое файла

### Ответ 304 - Not Modified

Если клиент отправил заголовок `If-None-Match` с корректным ETag, сервер вернет 304 без содержимого файла.

### Ответ 400 - Неверный запрос

```json
{
  "error": "File path is required"
}
```

```json
{
  "error": "Invalid file path encoding"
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

### Ответ 404 - Файл не найден

```json
{
  "error": "File not found"
}
```

### Ответ 500 - Внутренняя ошибка сервера

```json
{
  "error": "Failed to get file content"
}
```

---

## 🔐 Контроль доступа

### Правила доступа

- **Клиенты**: Могут получать доступ к файлам, связанным с их собственными запросами
- **Инженеры**: Могут получать доступ к файлам всех запросов и предложений
- **Администраторы**: Полный доступ ко всем файлам

### Фильтрация по статусу

- Возвращаются только **активные** файлы (`status: "active"`)
- Архивированные, удаленные или поврежденные файлы недоступны

---

## 🚀 Производительность и кэширование

### HTTP кэширование

**ETag поддержка:**
- Сервер генерирует ETag на основе ID файла и времени обновления
- Клиенты могут использовать `If-None-Match` для условных запросов
- При совпадении ETag возвращается 304 Not Modified

**Cache-Control:**
- Файлы кэшируются на 1 час (`max-age=3600`)
- Публичное кэширование разрешено (`public`)

### Streaming

- Файлы передаются потоком для эффективного использования памяти
- Поддержка больших файлов без загрузки в память целиком
- Автоматическое закрытие соединений при ошибках

---

## 🧪 Примеры использования

### HTML - отображение изображения

```html
<img src="http://localhost:8080/api/v1/files/serve/request/2025/09/23/8/photo.jpg" 
     alt="Фото поломки"
     style="max-width: 500px;">

<script>
// Добавляем токен авторизации
const img = document.querySelector('img');
fetch(img.src, {
  headers: {
    'Authorization': 'Bearer ' + localStorage.getItem('token')
  }
})
.then(response => response.blob())
.then(blob => {
  img.src = URL.createObjectURL(blob);
});
</script>
```

### JavaScript - загрузка файла

```javascript
const downloadFile = async (filePath, token) => {
  try {
    const response = await fetch(`http://localhost:8080/api/v1/files/serve/${encodeURIComponent(filePath)}`, {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    // Получаем имя файла из заголовков
    const contentDisposition = response.headers.get('Content-Disposition');
    const filename = contentDisposition 
      ? contentDisposition.split('filename=')[1].replace(/"/g, '')
      : 'download';

    // Создаем blob и скачиваем
    const blob = await response.blob();
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    window.URL.revokeObjectURL(url);
    document.body.removeChild(a);
  } catch (error) {
    console.error('Error downloading file:', error);
  }
};

// Использование
downloadFile('offer/2025/09/23/12/estimate.pdf', 'your-jwt-token');
```

### React - компонент для отображения файлов

```jsx
import React, { useState, useEffect } from 'react';

const FileViewer = ({ filePath, token }) => {
  const [fileUrl, setFileUrl] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const loadFile = async () => {
      try {
        const response = await fetch(`/api/v1/files/serve/${encodeURIComponent(filePath)}`, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        if (!response.ok) {
          throw new Error('Failed to load file');
        }

        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        setFileUrl(url);
      } catch (err) {
        setError(err.message);
      } finally {
        setLoading(false);
      }
    };

    loadFile();

    // Cleanup
    return () => {
      if (fileUrl) {
        URL.revokeObjectURL(fileUrl);
      }
    };
  }, [filePath, token]);

  if (loading) return <div>Загрузка...</div>;
  if (error) return <div>Ошибка: {error}</div>;

  const fileExtension = filePath.split('.').pop().toLowerCase();
  
  if (['jpg', 'jpeg', 'png', 'gif', 'webp'].includes(fileExtension)) {
    return <img src={fileUrl} alt="File" style={{ maxWidth: '100%' }} />;
  }
  
  if (['mp4', 'webm', 'ogg'].includes(fileExtension)) {
    return <video src={fileUrl} controls style={{ maxWidth: '100%' }} />;
  }
  
  if (fileExtension === 'pdf') {
    return <iframe src={fileUrl} style={{ width: '100%', height: '600px' }} />;
  }

  return <a href={fileUrl} download>Скачать файл</a>;
};

export default FileViewer;
```

### cURL - скачивание с сохранением

```bash
# Скачать файл с сохранением оригинального имени
curl -H "Authorization: Bearer <token>" \
  -J -O \
  "http://localhost:8080/api/v1/files/serve/offer/2025/09/23/12/estimate.pdf"

# Скачать с указанием имени файла
curl -H "Authorization: Bearer <token>" \
  -o "my_estimate.pdf" \
  "http://localhost:8080/api/v1/files/serve/offer/2025/09/23/12/estimate.pdf"
```

---

## 📊 Поддерживаемые типы файлов

### Изображения
- **JPEG** (`.jpg`, `.jpeg`) - `image/jpeg`
- **PNG** (`.png`) - `image/png`
- **GIF** (`.gif`) - `image/gif`
- **WebP** (`.webp`) - `image/webp`

### Видео
- **MP4** (`.mp4`) - `video/mp4`
- **WebM** (`.webm`) - `video/webm`
- **OGG** (`.ogv`) - `video/ogg`

### Документы
- **PDF** (`.pdf`) - `application/pdf`
- **Text** (`.txt`) - `text/plain`
- **Word** (`.doc`, `.docx`) - `application/msword`, `application/vnd.openxmlformats-officedocument.wordprocessingml.document`
- **Excel** (`.xls`, `.xlsx`) - `application/vnd.ms-excel`, `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

---

## 🔄 Сравнение с другими методами

### vs. `/files/by-paths` (POST)

| Аспект | `/files/serve/{path}` (GET) | `/files/by-paths` (POST) |
|--------|----------------------------|--------------------------|
| **Назначение** | Прямая отдача файла | Получение метаданных + URL |
| **Ответ** | Бинарное содержимое | JSON с информацией |
| **Кэширование** | Полная поддержка HTTP кэша | Только метаданные |
| **Использование** | Отображение в браузере | Получение ссылок для скачивания |
| **Производительность** | Прямой доступ | Дополнительный запрос к S3 |

### vs. `/files/{id}/download` (GET)

| Аспект | `/files/serve/{path}` | `/files/{id}/download` |
|--------|----------------------|------------------------|
| **Идентификация** | По пути хранения | По ID файла |
| **Удобство** | Прямое использование путей | Требует знания ID |
| **Безопасность** | Проверка доступа по пути | Проверка доступа по ID |

---

## 📝 Примечания

- **URL Encoding**: Пути с специальными символами должны быть URL-encoded
- **Кэширование**: Используйте ETag для эффективного кэширования
- **Безопасность**: Каждый запрос проверяется на права доступа
- **Производительность**: Файлы передаются потоком без загрузки в память
- **Совместимость**: Работает со всеми современными браузерами

---

*Этот API метод обеспечивает прямой и эффективный доступ к файлам для отображения в веб-приложениях, с полной поддержкой кэширования и безопасности.*
