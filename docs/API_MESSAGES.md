# Messages API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Messages API provides real-time communication between customers and engineers within the context of repair requests. Messages support text content and file attachments.

## Endpoints

### Get All Messages

**GET** `/messages`

Retrieves a paginated list of messages with filtering capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `request_id` (integer, optional): Filter by request
- `sender_id` (integer, optional): Filter by sender
- `receiver_id` (integer, optional): Filter by receiver
- `is_read` (boolean, optional): Filter by read status
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)

**Response 200 - Success:**
```json
{
  "success": true,
  "messages": [
    {
      "id": 1,
      "request_id": 1,
      "sender_id": 1,
      "receiver_id": 2,
      "content": "Hello! I have reviewed your offer for the CNC machine repair. When can you start the work?",
      "is_read": false,
      "created_at": "2025-01-15T16:00:00Z",
      "updated_at": "2025-01-15T16:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 3,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get Message by ID

**GET** `/messages/{id}`

Retrieves a specific message by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Message ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": {
    "id": 1,
    "request_id": 1,
    "sender_id": 1,
    "receiver_id": 2,
    "content": "Hello! I have reviewed your offer for the CNC machine repair. When can you start the work?",
    "is_read": false,
    "created_at": "2025-01-15T16:00:00Z",
    "updated_at": "2025-01-15T16:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Message not found"
}
```

### Send Message

**POST** `/messages`

Sends a new message within a repair request context.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "request_id": "integer (required)",
  "receiver_id": "integer (required)",
  "content": "string (required, max 2000 chars)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Message sent successfully",
  "message_data": {
    "id": 2,
    "request_id": 1,
    "sender_id": 2,
    "receiver_id": 1,
    "content": "Thank you for accepting my offer! I can start the work tomorrow morning at 9 AM. I'll bring all necessary tools and parts.",
    "is_read": false,
    "created_at": "2025-01-15T17:00:00Z",
    "updated_at": "2025-01-15T17:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: content is required"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "You don't have permission to send messages in this request"
}
```

### Send Message with Files

**POST** `/messages/with-files`

Sends a new message with file attachments within a repair request context.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

**Form Fields:**
- `request_id` (string, required): ID of the request this message belongs to
- `receiver_id` (string, optional): ID of the message receiver (null for broadcast)
- `type` (string, optional): Message type: `text`, `file`, `image`, `system` (default: `file`)
- `content` (string, optional): Message content (default: "📎 File attachment")
- `files` (file[], optional): Array of files to upload

**Supported File Types:**
- Images: JPEG, PNG, GIF, WebP
- Documents: PDF, TXT, DOC, DOCX, XLS, XLSX
- Archives: ZIP, RAR
- Media: MP4, AVI, QuickTime, MP3, WAV, OGG
- Max file size: 100MB per file

**Response 201 - Success:**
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
    "created_at": "2025-09-24T10:30:00Z",
    "updated_at": "2025-09-24T10:30:00Z"
  },
  "uploaded_files": [
    {
      "id": 456,
      "original_name": "repair_photo_1.jpg",
      "storage_path": "message/2025/09/24/123/repair_photo_1.jpg",
      "mime_type": "image/jpeg",
      "file_type": "image",
      "size": 2048576,
      "status": "active"
    }
  ]
}
```

**Response 400 - Bad Request:**
```json
{
  "success": false,
  "error": "request_id is required"
}
```

**Response 413 - File Too Large:**
```json
{
  "success": false,
  "error": "file size exceeds 100MB limit"
}
```

**Response 415 - Unsupported Media Type:**
```json
{
  "success": false,
  "error": "file type not allowed: application/x-executable"
}
```

### Mark Message as Read

**PUT** `/messages/{id}/read`

Marks a message as read. Only the receiver can mark a message as read.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Message ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Message marked as read",
  "message_data": {
    "id": 1,
    "request_id": 1,
    "sender_id": 1,
    "receiver_id": 2,
    "content": "Hello! I have reviewed your offer for the CNC machine repair. When can you start the work?",
    "is_read": true,
    "created_at": "2025-01-15T16:00:00Z",
    "updated_at": "2025-01-15T18:00:00Z"
  }
}
```

**Response 403 - Not Receiver:**
```json
{
  "success": false,
  "error": "Only the receiver can mark message as read"
}
```

### Mark All Messages as Read

**PUT** `/messages/read-all`

Marks all unread messages for the current user as read.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `request_id` (integer, optional): Mark as read only for specific request

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "All messages marked as read",
  "marked_count": 5
}
```

### Delete Message

**DELETE** `/messages/{id}`

Soft deletes a message. Only the sender can delete their own messages.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Message ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Message deleted successfully"
}
```

**Response 403 - Not Sender:**
```json
{
  "success": false,
  "error": "Only the sender can delete this message"
}
```

### Get Messages by Request

**GET** `/requests/{request_id}/messages`

Retrieves all messages for a specific repair request.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `request_id` (integer, required): Request ID

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 50, max: 100)

**Response 200 - Success:**
```json
{
  "success": true,
  "messages": [
    {
      "id": 1,
      "request_id": 1,
      "sender_id": 1,
      "receiver_id": 2,
      "content": "Hello! I have reviewed your offer for the CNC machine repair.",
      "is_read": true,
      "created_at": "2025-01-15T16:00:00Z",
      "updated_at": "2025-01-15T18:00:00Z"
    },
    {
      "id": 2,
      "request_id": 1,
      "sender_id": 2,
      "receiver_id": 1,
      "content": "Thank you for accepting my offer! I can start tomorrow morning.",
      "is_read": false,
      "created_at": "2025-01-15T17:00:00Z",
      "updated_at": "2025-01-15T17:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 50,
    "total": 2,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get Unread Messages Count

**GET** `/messages/unread-count`

Retrieves the count of unread messages for the current user.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "unread_count": 3,
  "by_request": {
    "1": 2,
    "3": 1
  }
}
```

### Get Conversation

**GET** `/messages/conversation`

Retrieves messages between two users within a request context.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `request_id` (integer, required): Request ID
- `user_id` (integer, required): Other user ID
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 50, max: 100)

**Response 200 - Success:**
```json
{
  "success": true,
  "messages": [
    {
      "id": 1,
      "request_id": 1,
      "sender_id": 1,
      "receiver_id": 2,
      "content": "Hello! I have reviewed your offer.",
      "is_read": true,
      "created_at": "2025-01-15T16:00:00Z",
      "updated_at": "2025-01-15T18:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 50,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

## Message Rules

- Messages are tied to repair requests
- Only participants in a request can send/receive messages
- Participants include: request creator, engineers with offers, admins
- Messages have a maximum length of 2000 characters
- Messages are ordered by creation time (newest first in lists)
- Soft deletion preserves message history

## Error Codes

- `MESSAGE_NOT_FOUND` - Message with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access message
- `VALIDATION_ERROR` - Message validation failed
- `REQUEST_NOT_FOUND` - Associated request not found
- `RECEIVER_NOT_FOUND` - Specified receiver not found
- `NOT_PARTICIPANT` - User is not a participant in the request

## Permissions

- **Request Participants**: Can send and receive messages within their requests
- **Customers**: Can message engineers who have made offers on their requests
- **Engineers**: Can message customers whose requests they have made offers on
- **Admins**: Can view and participate in all message conversations

## Real-time Features

- Messages support real-time delivery (WebSocket integration recommended)
- Read receipts are tracked automatically
- Unread message counts are updated in real-time
- Message notifications can be sent via the notification system
