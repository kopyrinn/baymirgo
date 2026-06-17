# 📋 Baimir API Endpoints Documentation

## 🔐 **Authentication**

### 1. POST `/api/v1/auth/register`
**Request:**
```json
{
  "name": "string",
  "surname": "string", 
  "email": "string",
  "phone": "string",
  "password": "string",
  "role": "customer" | "engineer" | "admin"
}
```
**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "name": "string",
    "surname": "string",
    "email": "string",
    "phone": "string",
    "role": "customer",
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  },
  "tokens": {
    "access_token": "jwt_token_here",
    "refresh_token": "refresh_token_here"
  }
}
```

### 2. POST `/api/v1/auth/login`
**Request:**
```json
{
  "email": "string",
  "password": "string"
}
```
**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "user": {
    "id": 1,
    "name": "string",
    "surname": "string",
    "email": "string",
    "phone": "string",
    "role": "customer",
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  },
  "tokens": {
    "access_token": "jwt_token_here",
    "refresh_token": "refresh_token_here"
  }
}
```

---

## 🏭 **Machines**

### 3. GET `/api/v1/machines`
**Query Parameters:**
- `page` (optional): number, default 1
- `page_size` (optional): number, default 20
- `search` (optional): string
- `category` (optional): string
- `status` (optional): "operational" | "under_maintenance" | "out_of_order" | "retired"

**Response:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "name": "CNC Machine Model X",
        "model": "X-2000",
        "manufacturer": "TechCorp",
        "category": "CNC",
        "serial_number": "SN123456",
        "status": "operational",
        "location": "Factory Floor A",
        "installation_date": "2020-01-15T00:00:00Z",
        "last_maintenance": "2024-12-01T00:00:00Z",
        "next_maintenance": "2025-03-01T00:00:00Z",
        "specifications": {
          "power": "15kW",
          "weight": "2500kg",
          "dimensions": "2x3x2m"
        },
        "created_at": "2025-01-15T10:30:00Z",
        "updated_at": "2025-01-15T10:30:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "pageSize": 20,
    "totalPages": 3
  },
  "message": "Success"
}
```

### 4. GET `/api/v1/machines/{id}`
**Response:**
```json
{
  "success": true,
  "data": {
    "machine": {
      "id": 1,
      "name": "CNC Machine Model X",
      "model": "X-2000",
      "manufacturer": "TechCorp",
      "category": "CNC",
      "serial_number": "SN123456",
      "status": "operational",
      "location": "Factory Floor A",
      "installation_date": "2020-01-15T00:00:00Z",
      "last_maintenance": "2024-12-01T00:00:00Z",
      "next_maintenance": "2025-03-01T00:00:00Z",
      "specifications": {
        "power": "15kW",
        "weight": "2500kg",
        "dimensions": "2x3x2m"
      },
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    }
  },
  "message": "Success"
}
```

### 4.1. POST `/api/v1/machines/with-files`
**Content-Type:** `multipart/form-data`

**Form Data:**
- `manufacturer`: string (required)
- `country`: string (required)
- `model`: string (required)
- `year`: number (required)
- `serial_number`: string (required)
- `description`: string (required)
- `files`: File[] (multiple files, optional)

**Example cURL:**
```bash
curl -X POST \
  -H "Authorization: Bearer <customer_admin_or_engineer_token>" \
  -F "manufacturer=Siemens" \
  -F "country=Germany" \
  -F "model=SINUMERIK 840D" \
  -F "year=2020" \
  -F "serial_number=SN123456789" \
  -F "description=CNC станок для высокоточной обработки" \
  -F "files=@machine_photo1.jpg" \
  -F "files=@machine_photo2.jpg" \
  -F "files=@technical_specs.pdf" \
  "http://localhost:8080/api/v1/machines/with-files"
```

**Response:**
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
    "serial_number": "SN123456789",
    "description": "CNC станок для высокоточной обработки",
    "attachments": [
      "machine/2025/09/23/15/machine_photo1.jpg",
      "machine/2025/09/23/15/machine_photo2.jpg",
      "machine/2025/09/23/15/technical_specs.pdf"
    ],
    "archived": false,
    "created_at": "2025-09-23T08:15:30Z",
    "updated_at": "2025-09-23T08:15:30Z"
  },
  "uploaded_files": [
    {
      "id": 1,
      "original_name": "machine_photo1.jpg",
      "storage_name": "machine_photo1.jpg",
      "storage_path": "machine/2025/09/23/15/machine_photo1.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 2048000,
      "status": "active",
      "uploader_id": 1,
      "entity_type": "machine",
      "entity_id": 15,
      "description": "Machine attachment",
      "tags": ["machine", "attachment"],
      "created_at": "2025-09-23T08:15:30Z"
    }
  ]
}
```

---

## 🎫 **Requests**

### 5. GET `/api/v1/requests`
**Query Parameters:**
- `page` (optional): number, default 1
- `page_size` (optional): number, default 20
- `search` (optional): string
- `status` (optional): "pending" | "active" | "completed" | "cancelled"
- `priority` (optional): "low" | "medium" | "high" | "critical"

**Response:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "customer_id": 1,
        "machine_id": 2,
        "title": "Bearing replacement needed",
        "description": "Main bearing is making noise and needs replacement",
        "status": "pending",
        "priority": "high",
        "location": "Factory Floor B",
        "attachments": ["photo1.jpg", "video1.mp4"],
        "budget": 5000,
        "deadline": "2025-02-15T00:00:00Z",
        "created_at": "2025-01-15T10:30:00Z",
        "updated_at": "2025-01-15T10:30:00Z"
      }
    ],
    "total": 25,
    "page": 1,
    "pageSize": 20,
    "totalPages": 2
  },
  "message": "Success"
}
```

### 6. GET `/api/v1/requests/{id}`
**Response:**
```json
{
  "success": true,
  "data": {
    "request": {
      "id": 1,
      "customer_id": 1,
      "machine_id": 2,
      "title": "Bearing replacement needed",
      "description": "Main bearing is making noise and needs replacement",
      "status": "pending",
      "priority": "high",
      "location": "Factory Floor B",
      "attachments": ["photo1.jpg", "video1.mp4"],
      "budget": 5000,
      "deadline": "2025-02-15T00:00:00Z",
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    }
  },
  "message": "Success"
}
```

### 7. POST `/api/v1/requests/with-files`
**Content-Type:** `multipart/form-data`

**Form Data:**
- `machine_id`: number (required)
- `title`: string (required)
- `description`: string (required)
- `priority`: "low" | "medium" | "high" | "critical" (required)
- `location`: string (required)
- `budget`: number (optional)
- `deadline`: string (ISO 8601 format, optional)
- `files`: File[] (multiple files, optional)

**Example cURL:**
```bash
curl -X POST http://localhost:8080/api/v1/requests/with-files \
  -H "Authorization: Bearer $TOKEN" \
  -F "machine_id=1" \
  -F "title=CNC Machine Repair" \
  -F "description=Machine needs repair" \
  -F "priority=high" \
  -F "location=Factory Floor A" \
  -F "budget=75000" \
  -F "deadline=2025-09-30T10:00:00Z" \
  -F "files=@photo1.jpg" \
  -F "files=@document.pdf"
```

**Response:**
```json
{
  "files_count": 2,
  "message": "Request created successfully",
  "request": {
    "id": 4,
    "customer_id": 5,
    "machine_id": 1,
    "title": "CNC Machine Repair",
    "description": "Machine needs repair",
    "status": "pending",
    "priority": "high",
    "location": "Factory Floor A",
    "budget": 75000,
    "deadline": "2025-09-30T10:00:00Z",
    "created_at": "2025-09-22T23:05:02.435798Z",
    "updated_at": "2025-09-22T23:05:02.435798Z"
  },
  "uploaded_files": [
    {
      "id": 1,
      "original_name": "photo1.jpg",
      "storage_name": "7987135f-8490-4952-86e8-ac9c5c8da606.jpg",
      "storage_path": "request/2025/09/22/4/7987135f-8490-4952-86e8-ac9c5c8da606.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 1024,
      "status": "active",
      "uploader_id": 5,
      "entity_type": "request",
      "entity_id": 4,
      "description": "Request attachment",
      "tags": ["request", "attachment"],
      "created_at": "2025-09-22T23:05:02Z"
    }
  ]
}
```

---

## 💼 **Offers**

### 8. GET `/api/v1/requests/{request_id}/offers`
**Query Parameters:**
- `page` (optional): number, default 1
- `limit` (optional): number, default 20

**Response:**
```json
{
  "success": true,
  "data": {
    "count": 3,
    "offers": [
      {
        "id": 1,
        "request_id": 1,
        "engineer_id": 5,
        "price": 4500,
        "description": "I can replace the bearing with high-quality parts",
        "status": "pending",
        "estimated_duration": 8,
        "start_date": "2025-01-20T09:00:00Z",
        "attachments": ["plan.pdf"],
        "created_at": "2025-01-16T10:30:00Z",
        "updated_at": "2025-01-16T10:30:00Z"
      }
    ],
    "request_id": 1
  },
  "message": "Success"
}
```

### 9. POST `/api/v1/offers`
**Request:**
```json
{
  "request_id": 1,
  "price": 4500,
  "description": "I can replace the bearing with high-quality parts",
  "estimated_duration": 8,
  "start_date": "2025-01-20T09:00:00Z",
  "attachments": ["plan.pdf"]
}
```
**Response:**
```json
{
  "success": true,
  "message": "Offer created successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 5,
    "price": 4500,
    "description": "I can replace the bearing with high-quality parts",
    "status": "pending",
    "estimated_duration": 8,
    "start_date": "2025-01-20T09:00:00Z",
    "attachments": ["plan.pdf"],
    "created_at": "2025-01-16T10:30:00Z",
    "updated_at": "2025-01-16T10:30:00Z"
  }
}
```

### 9.1. POST `/api/v1/offers/with-files`
**Content-Type:** `multipart/form-data`

**Form Data:**
- `request_id`: number (required)
- `price`: number (required)
- `description`: string (required)
- `estimated_duration`: number (required)
- `start_date`: string (ISO 8601 format, required)
- `files`: File[] (multiple files, optional)

**Example cURL:**
```bash
curl -X POST \
  -H "Authorization: Bearer <engineer_token>" \
  -F "request_id=5" \
  -F "price=150000" \
  -F "description=Замена аккумулятора и диагностика электрической системы" \
  -F "estimated_duration=4" \
  -F "start_date=2025-09-25T09:00:00Z" \
  -F "files=@estimate.pdf" \
  -F "files=@battery_photo.jpg" \
  "http://localhost:8080/api/v1/offers/with-files"
```

**Response:**
```json
{
  "message": "Offer created successfully",
  "files_count": 2,
  "offer": {
    "id": 12,
    "request_id": 5,
    "engineer_id": 3,
    "price": 150000,
    "description": "Замена аккумулятора и диагностика...",
    "status": "pending",
    "estimated_duration": 4,
    "attachments": [
      "offer/2025/09/23/12/file1.pdf",
      "offer/2025/09/23/12/file2.jpg"
    ],
    "created_at": "2025-09-23T06:15:30Z",
    "updated_at": "2025-09-23T06:15:30Z"
  },
  "uploaded_files": [
    {
      "id": 1,
      "original_name": "estimate.pdf",
      "storage_name": "file1.pdf",
      "storage_path": "offer/2025/09/23/12/file1.pdf",
      "mime_type": "application/pdf",
      "file_type": "document",
      "size": 1024,
      "status": "active",
      "uploader_id": 3,
      "entity_type": "offer",
      "entity_id": 12,
      "description": "Offer attachment",
      "tags": ["offer", "attachment"],
      "created_at": "2025-09-23T06:15:30Z"
    }
  ]
}
```

### 10. POST `/api/v1/offers/{id}/accept`
**Request:** (empty body)
**Response:**
```json
{
  "success": true,
  "message": "Offer accepted successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 5,
    "price": 4500,
    "description": "I can replace the bearing with high-quality parts",
    "status": "accepted",
    "estimated_duration": 8,
    "start_date": "2025-01-20T09:00:00Z",
    "attachments": ["plan.pdf"],
    "created_at": "2025-01-16T10:30:00Z",
    "updated_at": "2025-01-17T14:30:00Z"
  }
}
```

### 11. POST `/api/v1/offers/{id}/reject`
**Request:**
```json
{
  "reason": "Price too high"
}
```
**Response:**
```json
{
  "success": true,
  "message": "Offer rejected successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 5,
    "price": 4500,
    "description": "I can replace the bearing with high-quality parts",
    "status": "rejected",
    "estimated_duration": 8,
    "start_date": "2025-01-20T09:00:00Z",
    "attachments": ["plan.pdf"],
    "created_at": "2025-01-16T10:30:00Z",
    "updated_at": "2025-01-17T14:30:00Z"
  }
}
```

### 12. GET `/api/v1/engineers/{engineer_id}/offers`
**Authorization:** Only the engineer themselves or admin can access this endpoint

**Query Parameters:**
- `page` (optional): number, default 1
- `limit` (optional): number, default 20
- `status` (optional): "pending" | "accepted" | "rejected" | "withdrawn"

**Response:**
```json
{
  "count": 1,
  "engineer_id": 12,
  "offers": [
    {
      "id": 2,
      "request_id": 3,
      "engineer_id": 12,
      "price": 60000,
      "description": "Sdk mmmso akmdw njvjhek a,sd,wq",
      "status": "accepted",
      "estimated_duration": 3,
      "start_date": "2025-10-02T09:50:00Z",
      "attachments": [],
      "created_at": "2025-09-22T20:42:37.809823Z",
      "updated_at": "2025-09-22T21:33:54.516622Z"
    }
  ]
}
```

---

## 📁 **Files**

### 15. POST `/api/v1/files/by-paths`
**Request:**
```json
{
  "paths": [
    "request/2025/09/23/8/92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG",
    "request/2025/09/23/8/3ee567ce-6f11-4769-8e67-02278ef86ec8.PNG"
  ]
}
```
**Response:**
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
    }
  ],
  "count": 1
}
```

### 15.1. GET `/api/v1/files/serve/{path}`
**Description:** Direct file serving endpoint that returns binary file content instead of JSON with presigned URLs.

**Headers:**
- `Authorization: Bearer <token>` (required)

**URL Parameters:**
- `path`: URL-encoded storage path of the file

**Example URLs:**
```
GET /api/v1/files/serve/request%2F2025%2F09%2F23%2F8%2F92fc7996-e381-4b1f-82ad-dbcfac90d972.JPG
GET /api/v1/files/serve/offer%2F2025%2F09%2F23%2F12%2Ffile1.pdf
```

**Response Headers:**
```
Content-Type: image/jpeg
Content-Length: 3140853
Content-Disposition: inline; filename="IMG_3288.PNG"
Cache-Control: public, max-age=3600
ETag: "4-1695456789"
```

**Response:** Binary file content

**Features:**
- ✅ **Direct file serving** - Returns binary content, not JSON
- ✅ **HTTP caching** - ETag support and Cache-Control headers
- ✅ **Streaming** - Efficient transfer of large files
- ✅ **Content-Type detection** - Automatic MIME type setting
- ✅ **Authorization** - JWT token required for access
- ✅ **Role-based access** - Same permissions as `/files/by-paths`

**Usage Examples:**

HTML - Direct image display:
```html
<img src="/api/v1/files/serve/request%2F2025%2F09%2F23%2F8%2Fphoto.jpg"
     alt="Request photo">
```

JavaScript - With authentication:
```javascript
const token = localStorage.getItem('baimir_token');
fetch('/api/v1/files/serve/request%2F2025%2F09%2F23%2F8%2Fphoto.jpg', {
  headers: { 'Authorization': 'Bearer ' + token }
})
.then(response => response.blob())
.then(blob => {
  const url = URL.createObjectURL(blob);
  document.getElementById('image').src = url;
});
```

cURL - File download:
```bash
curl -H "Authorization: Bearer <token>" \
  -o "photo.jpg" \
  "http://localhost:8080/api/v1/files/serve/request%2F2025%2F09%2F23%2F8%2Fphoto.jpg"
```

---

## 📊 **Statistics** (optional)

### 13. GET `/api/v1/machines/stats`
**Response:**
```json
{
  "success": true,
  "data": {
    "total": 100,
    "operational": 85,
    "under_maintenance": 10,
    "out_of_order": 3,
    "retired": 2
  },
  "message": "Success"
}
```

### 14. GET `/api/v1/requests/stats`
**Response:**
```json
{
  "success": true,
  "data": {
    "total": 50,
    "pending": 15,
    "active": 20,
    "completed": 12,
    "cancelled": 3
  },
  "message": "Success"
}
```

---

## 🔑 **Важные моменты:**

### **Аутентификация:**
- Все endpoints кроме `/auth/login` и `/auth/register` требуют JWT токен в заголовке `Authorization: Bearer <token>`

### **Бизнес-логика:**
1. **При принятии предложения** (`POST /offers/{id}/accept`):
   - Предложение становится `status: "accepted"`
   - Заявка становится `status: "active"`
   - Все остальные предложения на эту заявку становятся `status: "rejected"`

2. **Роли и доступы:**
   - **Customer**: может создавать заявки, принимать/отклонять предложения на свои заявки
   - **Engineer**: может просматривать заявки со статусом "pending", создавать предложения
   - **Admin**: полный доступ ко всему

### **Форматы дат:**
- Все даты в формате RFC3339/ISO 8601: `"2025-01-15T10:30:00Z"`

### **Ошибки:**
Все ошибки должны возвращать:
```json
{
  "success": false,
  "error": "Error message here",
  "code": "ERROR_CODE"
}
```
