# Files API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Files API provides secure file upload, download, and management capabilities. Files are stored in S3-compatible storage and can be associated with various entities like requests, offers, messages, and repair records.

## Endpoints

### Upload File

**POST** `/files`

Uploads a file and associates it with an entity.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

**Form Data:**
- `file` (file, required): The file to upload
- `entity_type` (string, required): Entity type (request, offer, message, repair_history, machine)
- `entity_id` (integer, required): Entity ID
- `description` (string, optional): File description

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "File uploaded successfully",
  "file": {
    "id": 1,
    "filename": "machine_diagram.pdf",
    "original_filename": "CNC_Machine_Diagram_v2.pdf",
    "file_path": "files/2025/01/15/abc123-machine_diagram.pdf",
    "file_size": 2048576,
    "mime_type": "application/pdf",
    "entity_type": "request",
    "entity_id": 1,
    "uploader_id": 1,
    "description": "Machine wiring diagram for troubleshooting",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T14:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "File size exceeds maximum limit of 100MB"
}
```

**Response 413 - File Too Large:**
```json
{
  "success": false,
  "error": "File size exceeds maximum allowed size"
}
```

**Response 415 - Unsupported Media Type:**
```json
{
  "success": false,
  "error": "File type not allowed. Supported types: pdf, doc, docx, jpg, jpeg, png, gif, txt, csv, xlsx"
}
```

### Get All Files

**GET** `/files`

Retrieves a paginated list of files with filtering capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `entity_type` (string, optional): Filter by entity type
- `entity_id` (integer, optional): Filter by entity ID
- `uploader_id` (integer, optional): Filter by uploader
- `mime_type` (string, optional): Filter by MIME type
- `search` (string, optional): Search in filename and description

**Response 200 - Success:**
```json
{
  "success": true,
  "files": [
    {
      "id": 1,
      "filename": "machine_diagram.pdf",
      "original_filename": "CNC_Machine_Diagram_v2.pdf",
      "file_path": "files/2025/01/15/abc123-machine_diagram.pdf",
      "file_size": 2048576,
      "mime_type": "application/pdf",
      "entity_type": "request",
      "entity_id": 1,
      "uploader_id": 1,
      "description": "Machine wiring diagram for troubleshooting",
      "created_at": "2025-01-15T14:00:00Z",
      "updated_at": "2025-01-15T14:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 5,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get File by ID

**GET** `/files/{id}`

Retrieves file metadata by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): File ID

**Response 200 - Success:**
```json
{
  "success": true,
  "file": {
    "id": 1,
    "filename": "machine_diagram.pdf",
    "original_filename": "CNC_Machine_Diagram_v2.pdf",
    "file_path": "files/2025/01/15/abc123-machine_diagram.pdf",
    "file_size": 2048576,
    "mime_type": "application/pdf",
    "entity_type": "request",
    "entity_id": 1,
    "uploader_id": 1,
    "description": "Machine wiring diagram for troubleshooting",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T14:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "File not found"
}
```

### Download File

**GET** `/files/{id}/download`

Downloads the actual file content.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): File ID

**Response 200 - Success:**
```
Content-Type: application/pdf (or appropriate MIME type)
Content-Disposition: attachment; filename="CNC_Machine_Diagram_v2.pdf"
Content-Length: 2048576

[Binary file content]
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "File not found"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "You don't have permission to download this file"
}
```

### Update File

**PUT** `/files/{id}`

Updates file metadata. Only the uploader or admin can update.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): File ID

**Request Body:**
```json
{
  "description": "string (optional)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "File updated successfully",
  "file": {
    "id": 1,
    "filename": "machine_diagram.pdf",
    "original_filename": "CNC_Machine_Diagram_v2.pdf",
    "file_path": "files/2025/01/15/abc123-machine_diagram.pdf",
    "file_size": 2048576,
    "mime_type": "application/pdf",
    "entity_type": "request",
    "entity_id": 1,
    "uploader_id": 1,
    "description": "Updated machine wiring diagram with latest modifications",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T16:00:00Z"
  }
}
```

### Delete File

**DELETE** `/files/{id}`

Soft deletes a file. Only the uploader or admin can delete.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): File ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "File deleted successfully"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "You don't have permission to delete this file"
}
```

### Get Files by Entity

**GET** `/files/entity/{entity_type}/{entity_id}`

Retrieves all files associated with a specific entity.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `entity_type` (string, required): Entity type
- `entity_id` (integer, required): Entity ID

**Response 200 - Success:**
```json
{
  "success": true,
  "files": [
    {
      "id": 1,
      "filename": "machine_diagram.pdf",
      "original_filename": "CNC_Machine_Diagram_v2.pdf",
      "file_path": "files/2025/01/15/abc123-machine_diagram.pdf",
      "file_size": 2048576,
      "mime_type": "application/pdf",
      "entity_type": "request",
      "entity_id": 1,
      "uploader_id": 1,
      "description": "Machine wiring diagram for troubleshooting",
      "created_at": "2025-01-15T14:00:00Z",
      "updated_at": "2025-01-15T14:00:00Z"
    }
  ]
}
```

### Get File Statistics

**GET** `/files/stats`

Retrieves statistics about files in the system.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "stats": {
    "total_files": 125,
    "total_size_bytes": 524288000,
    "total_size_mb": 500.0,
    "by_entity_type": {
      "request": 45,
      "offer": 20,
      "message": 35,
      "repair_history": 15,
      "machine": 10
    },
    "by_mime_type": {
      "application/pdf": 60,
      "image/jpeg": 30,
      "image/png": 20,
      "text/plain": 10,
      "application/vnd.ms-excel": 5
    },
    "average_file_size_mb": 4.0,
    "files_this_month": 25,
    "files_last_month": 30
  }
}
```

## File Upload Rules

### Supported File Types
- **Documents**: PDF, DOC, DOCX, TXT, CSV, XLSX
- **Images**: JPG, JPEG, PNG, GIF
- **Archives**: ZIP (limited support)

### File Size Limits
- Maximum file size: 100MB per file
- Maximum total storage per user: 100MB (configurable)
- Maximum files per entity: 20 files

### File Naming
- Original filename is preserved in metadata
- Stored filename includes UUID prefix for uniqueness
- Files are organized by date hierarchy: `/files/YYYY/MM/DD/`

## Security Features

- All uploads are scanned for malicious content
- File type validation based on content, not just extension
- Access control based on entity permissions
- Virus scanning integration (optional)
- Automatic file encryption at rest

## Error Codes

- `FILE_NOT_FOUND` - File with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access file
- `FILE_TOO_LARGE` - File exceeds maximum size limit
- `UNSUPPORTED_FILE_TYPE` - File type not allowed
- `STORAGE_QUOTA_EXCEEDED` - User storage quota exceeded
- `UPLOAD_FAILED` - File upload to storage failed
- `VIRUS_DETECTED` - File contains malicious content

## Entity Types

- `request` - Files attached to repair requests
- `offer` - Files attached to engineer offers
- `message` - Files attached to messages
- `repair_history` - Files attached to repair records
- `machine` - Files attached to machine records

## Permissions

- **File Uploader**: Can view, update, and delete their own files
- **Entity Participants**: Can view files attached to entities they have access to
- **Customers**: Can access files related to their requests and machines
- **Engineers**: Can access files related to requests they're involved in
- **Admins**: Full access to all file operations

## Storage Integration

- Files are stored in S3-compatible object storage (Minio)
- Automatic backup and replication
- CDN integration for faster downloads
- Automatic cleanup of orphaned files
