# Messages with Files API Documentation

## 📋 **Overview**

The Messages with Files API allows users to send messages with file attachments in the Baimir platform. This endpoint supports multipart form data for uploading files along with message content.

## 🔗 **Endpoint**

### **Create Message with Files**

**POST** `/api/v1/messages/with-files`

Creates a new message with file attachments.

---

## 🛡️ **Authentication**

**Required:** Bearer token in Authorization header

```
Authorization: Bearer <access_token>
```

---

## 📤 **Request Format**

**Content-Type:** `multipart/form-data`

### **Form Fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `request_id` | string | ✅ Yes | ID of the request this message belongs to |
| `receiver_id` | string | ❌ No | ID of the message receiver (null for broadcast) |
| `type` | string | ❌ No | Message type: `text`, `file`, `image`, `system` (default: `file`) |
| `content` | string | ❌ No | Message content (default: "📎 File attachment") |
| `files` | file[] | ❌ No | Array of files to upload |

### **Supported File Types:**

- **Images:** JPEG, PNG, GIF, WebP
- **Documents:** PDF, TXT, DOC, DOCX, XLS, XLSX
- **Archives:** ZIP, RAR
- **Media:** MP4, AVI, QuickTime, MP3, WAV, OGG

### **File Limits:**
- **Max file size:** 100MB per file
- **Max files per message:** Multiple files supported

---

## 📥 **Response Format**

### **Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Message created successfully",
  "files_count": 2,
  "data": {
    "id": 123,
    "request_id": 11,
    "sender_id": 5,
    "receiver_id": 12,
    "type": "file",
    "content": "Here are the repair photos",
    "attachments": [
      "message/2025/09/24/123/repair_photo_1.jpg",
      "message/2025/09/24/123/repair_photo_2.jpg"
    ],
    "is_read": false,
    "read_at": null,
    "created_at": "2025-09-24T10:30:00Z",
    "updated_at": "2025-09-24T10:30:00Z"
  },
  "uploaded_files": [
    {
      "id": 456,
      "original_name": "repair_photo_1.jpg",
      "storage_name": "uuid_repair_photo_1.jpg",
      "storage_path": "message/2025/09/24/123/repair_photo_1.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 2048576,
      "status": "active",
      "uploader_id": 5,
      "entity_type": "message",
      "entity_id": 123,
      "description": "Message attachment",
      "tags": ["message", "attachment"],
      "created_at": "2025-09-24T10:30:00Z"
    }
  ],
  "action": "message_created",
  "should_close_modal": true,
  "show_notification": true
}
```

### **Error Responses:**

#### **400 Bad Request:**
```json
{
  "success": false,
  "error": "request_id is required"
}
```

#### **401 Unauthorized:**
```json
{
  "success": false,
  "error": "User not authenticated"
}
```

#### **403 Forbidden:**
```json
{
  "success": false,
  "error": "Access denied: user cannot send messages to this request"
}
```

#### **413 Payload Too Large:**
```json
{
  "success": false,
  "error": "file size exceeds 100MB limit"
}
```

#### **415 Unsupported Media Type:**
```json
{
  "success": false,
  "error": "file type not allowed: application/x-executable"
}
```

---

## 🧪 **Usage Examples**

### **Example 1: Send message with single image**

```bash
curl -X POST \
  -H "Authorization: Bearer your_jwt_token" \
  -F "request_id=11" \
  -F "receiver_id=12" \
  -F "type=image" \
  -F "content=Here's the repair progress photo" \
  -F "files=@repair_progress.jpg" \
  "http://localhost:8080/api/v1/messages/with-files"
```

### **Example 2: Send message with multiple files**

```bash
curl -X POST \
  -H "Authorization: Bearer your_jwt_token" \
  -F "request_id=11" \
  -F "content=Repair documentation and photos" \
  -F "files=@repair_report.pdf" \
  -F "files=@before_repair.jpg" \
  -F "files=@after_repair.jpg" \
  "http://localhost:8080/api/v1/messages/with-files"
```

### **Example 3: Broadcast message with files (no receiver_id)**

```bash
curl -X POST \
  -H "Authorization: Bearer your_jwt_token" \
  -F "request_id=11" \
  -F "type=file" \
  -F "content=Updated repair specifications for everyone" \
  -F "files=@updated_specs.pdf" \
  "http://localhost:8080/api/v1/messages/with-files"
```

### **Example 4: JavaScript/FormData**

```javascript
const formData = new FormData();
formData.append('request_id', '11');
formData.append('receiver_id', '12');
formData.append('type', 'image');
formData.append('content', 'Repair completed successfully!');
formData.append('files', fileInput.files[0]);
formData.append('files', fileInput.files[1]);

fetch('/api/v1/messages/with-files', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer ' + token
  },
  body: formData
})
.then(response => response.json())
.then(data => {
  console.log('Message sent:', data);
  console.log('Files uploaded:', data.files_count);
});
```

---

## 🔄 **Integration with WebSocket**

When a message with files is created, it automatically:

1. **Saves message to database** with file attachment paths
2. **Uploads files to storage** (Minio/S3)
3. **Broadcasts via WebSocket** to all connected participants
4. **Updates message attachments** with actual file paths

### **WebSocket Message Format:**

```json
{
  "type": "chat",
  "request_id": 11,
  "data": {
    "id": 123,
    "type": "file",
    "content": "Here are the repair photos",
    "attachments": [
      "message/2025/09/24/123/repair_photo_1.jpg",
      "message/2025/09/24/123/repair_photo_2.jpg"
    ],
    "sender_id": 5,
    "created_at": "2025-09-24T10:30:00Z"
  },
  "timestamp": 1695503945000
}
```

---

## 🔐 **Security & Permissions**

### **Access Control:**
- Only **request participants** can send messages
- **Customer** can send to their own requests
- **Engineer** can send to requests they have offers for
- **Admin** can send to any request

### **File Security:**
- File type validation based on MIME type
- File size limits (100MB per file)
- Virus scanning (if configured)
- Secure file storage with access control

### **Message Types:**
- `text` - Regular text messages
- `file` - Messages with file attachments
- `image` - Messages with image attachments
- `system` - System notifications (admin only)

---

## 📊 **File Storage Structure**

Files are stored with the following path structure:
```
message/
├── 2025/
│   └── 09/
│       └── 24/
│           └── {message_id}/
│               ├── file1.jpg
│               ├── file2.pdf
│               └── file3.docx
```

---

## 🚀 **Related Endpoints**

- `GET /api/v1/requests/{id}/messages` - Get message history
- `POST /api/v1/messages` - Send text-only message
- `WS /api/v1/ws/chat/{request_id}` - Real-time chat
- `GET /api/v1/files/{id}` - Get file details
- `GET /api/v1/files/{id}/download` - Download file

---

## ✅ **Best Practices**

1. **Always validate file types** on client side before upload
2. **Show upload progress** for large files
3. **Handle partial failures** gracefully (some files may fail)
4. **Use WebSocket** for real-time message delivery
5. **Implement retry logic** for failed uploads
6. **Compress images** before upload when possible
7. **Provide fallback** to REST API if WebSocket fails

---

## 🎯 **Use Cases**

- **Repair Progress Photos** - Engineers sharing work progress
- **Documentation Upload** - Sharing repair manuals, specifications
- **Before/After Comparisons** - Visual proof of completed work
- **Invoice Attachments** - Billing documents and receipts
- **Technical Diagrams** - Schematics and technical drawings
- **Video Demonstrations** - Showing repair procedures

**The Messages with Files API provides a complete solution for rich media communication in the Baimir repair platform!** 🎉
