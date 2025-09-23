# Machines API - Complete Guide

Base URL: `http://localhost:8080/api/v1`

## Overview

The Machines API provides comprehensive endpoints for managing industrial machines and equipment in the Baimir Platform. This API supports machine registration, search, filtering, archiving, and management operations with role-based access control.

## Authentication

All endpoints require JWT authentication via Bearer token:
```
Authorization: Bearer <access_token>
```

## Endpoints Summary

| Method | Endpoint | Description | Access |
|--------|----------|-------------|---------|
| `GET` | `/machines` | List all machines with filtering | All authenticated users |
| `GET` | `/machines/search` | Search machines by query | All authenticated users |
| `GET` | `/machines/{id}` | Get specific machine by ID | All authenticated users |
| `POST` | `/machines` | Create new machine | Customers, Admins |
| `PUT` | `/machines/{id}` | Update existing machine | Owner, Admins |
| `DELETE` | `/machines/{id}` | Delete machine (permanent) | Admins only |
| `POST` | `/machines/{id}/archive` | Archive machine | Owner, Admins |
| `POST` | `/machines/{id}/restore` | Restore archived machine | Owner, Admins |

---

## 📋 List All Machines

**GET** `/machines`

Retrieves a paginated list of machines with advanced filtering capabilities.

### Query Parameters

| Parameter | Type | Description | Default | Example |
|-----------|------|-------------|---------|---------|
| `page` | integer | Page number (1-based) | `1` | `?page=2` |
| `page_size` | integer | Items per page (max: 100) | `20` | `?page_size=50` |
| `manufacturer` | string | Filter by manufacturer | - | `?manufacturer=ACME` |
| `country` | string | Filter by country | - | `?country=Germany` |
| `model` | string | Filter by model | - | `?model=X1-2024` |
| `year` | integer | Filter by exact year | - | `?year=2024` |
| `year_from` | integer | Filter from year (inclusive) | - | `?year_from=2020` |
| `year_to` | integer | Filter to year (inclusive) | - | `?year_to=2024` |
| `search` | string | Full-text search | - | `?search=CNC` |
| `archived` | boolean | Include archived machines | - | `?archived=true` |

### Example Request
```bash
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines?page=1&page_size=10&manufacturer=ACME&year_from=2020"
```

### Response 200 - Success
```json
{
  "machines": [
    {
      "id": 1,
      "manufacturer": "ACME Manufacturing",
      "country": "Germany",
      "model": "X1-2024",
      "year": 2024,
      "description": "High-precision CNC machine for metal processing",
      "serial_number": "SN123456789",
      "attachments": ["file1.pdf", "manual.pdf"],
      "archived": false,
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z"
    }
  ],
  "total": 25,
  "page": 1,
  "page_size": 10,
  "total_pages": 3
}
```

---

## 🔍 Search Machines

**GET** `/machines/search`

Performs full-text search across machine data.

### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `q` | string | ✅ | Search query |
| `page` | integer | ❌ | Page number (default: 1) |
| `page_size` | integer | ❌ | Items per page (default: 20, max: 100) |

### Example Request
```bash
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines/search?q=CNC%20precision&page=1&page_size=10"
```

### Response 200 - Success
```json
{
  "machines": [
    {
      "id": 1,
      "manufacturer": "ACME Manufacturing",
      "country": "Germany",
      "model": "X1-2024",
      "year": 2024,
      "description": "High-precision CNC machine for metal processing",
      "serial_number": "SN123456789",
      "attachments": [],
      "archived": false,
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z"
    }
  ],
  "query": "CNC precision",
  "page": 1,
  "page_size": 10,
  "count": 1
}
```

### Response 400 - Missing Query
```json
{
  "success": false,
  "error": "Search query is required"
}
```

---

## 📄 Get Machine by ID

**GET** `/machines/{id}`

Retrieves detailed information about a specific machine.

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | ✅ | Machine ID |

### Example Request
```bash
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines/1"
```

### Response 200 - Success
```json
{
  "machine": {
    "id": 1,
    "manufacturer": "ACME Manufacturing",
    "country": "Germany",
    "model": "X1-2024",
    "year": 2024,
    "description": "High-precision CNC machine for metal processing",
    "serial_number": "SN123456789",
    "attachments": ["manual.pdf", "specs.pdf"],
    "archived": false,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

### Response 400 - Invalid ID
```json
{
  "success": false,
  "error": "Invalid machine ID"
}
```

### Response 404 - Not Found
```json
{
  "success": false,
  "error": "Machine not found"
}
```

---

## ➕ Create Machine

**POST** `/machines`

Creates a new machine record. Only customers and admins can create machines.

### Request Body

| Field | Type | Required | Validation | Description |
|-------|------|----------|------------|-------------|
| `manufacturer` | string | ✅ | 2-100 chars | Machine manufacturer |
| `country` | string | ✅ | 2-100 chars | Country of origin |
| `model` | string | ✅ | 1-100 chars | Machine model |
| `year` | integer | ✅ | 1900-2026 | Manufacturing year |
| `serial_number` | string | ✅ | 1-100 chars, unique | Serial number |
| `description` | string | ❌ | max 1000 chars | Machine description |
| `attachments` | array | ❌ | - | Array of file URLs |

### Example Request
```bash
curl -X POST \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "manufacturer": "ACME Manufacturing",
    "country": "Germany",
    "model": "X1-2024",
    "year": 2024,
    "serial_number": "SN123456789",
    "description": "High-precision CNC machine for metal processing",
    "attachments": []
  }' \
  "http://localhost:8080/api/v1/machines"
```

### Response 201 - Success
```json
{
  "machine": {
    "id": 1,
    "manufacturer": "ACME Manufacturing",
    "country": "Germany",
    "model": "X1-2024",
    "year": 2024,
    "description": "High-precision CNC machine for metal processing",
    "serial_number": "SN123456789",
    "attachments": [],
    "archived": false,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  },
  "message": "Machine created successfully"
}
```

### Response 400 - Validation Error
```json
{
  "success": false,
  "error": "validation error: year must be between 1900 and 2026"
}
```

### Response 409 - Duplicate Serial Number
```json
{
  "success": false,
  "error": "Machine with this serial number already exists"
}
```

---

## ✏️ Update Machine

**PUT** `/machines/{id}`

Updates an existing machine. Only the owner or admin can update a machine.

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | ✅ | Machine ID |

### Request Body (All fields optional)

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `manufacturer` | string | 2-100 chars | Machine manufacturer |
| `country` | string | 2-100 chars | Country of origin |
| `model` | string | 1-100 chars | Machine model |
| `year` | integer | 1900-2026 | Manufacturing year |
| `description` | string | max 1000 chars | Machine description |
| `attachments` | array | - | Array of file URLs |

### Example Request
```bash
curl -X PUT \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Updated description with new specifications",
    "year": 2024
  }' \
  "http://localhost:8080/api/v1/machines/1"
```

### Response 200 - Success
```json
{
  "machine": {
    "id": 1,
    "manufacturer": "ACME Manufacturing",
    "country": "Germany",
    "model": "X1-2024",
    "year": 2024,
    "description": "Updated description with new specifications",
    "serial_number": "SN123456789",
    "attachments": [],
    "archived": false,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T12:30:00Z"
  },
  "message": "Machine updated successfully"
}
```

### Response 400 - Invalid ID
```json
{
  "success": false,
  "error": "Invalid machine ID"
}
```

### Response 403 - Permission Denied
```json
{
  "success": false,
  "error": "You can only update your own machines"
}
```

### Response 404 - Not Found
```json
{
  "success": false,
  "error": "Machine not found"
}
```

---

## 🗑️ Delete Machine

**DELETE** `/machines/{id}`

Permanently deletes a machine. **Admin access only**.

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | ✅ | Machine ID |

### Example Request
```bash
curl -X DELETE \
  -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines/1"
```

### Response 200 - Success
```json
{
  "message": "Machine deleted successfully"
}
```

### Response 403 - Permission Denied
```json
{
  "success": false,
  "error": "Only administrators can delete machines"
}
```

---

## 📦 Archive Machine

**POST** `/machines/{id}/archive`

Archives a machine (soft delete). Owner or admin access required.

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | ✅ | Machine ID |

### Example Request
```bash
curl -X POST \
  -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines/1/archive"
```

### Response 200 - Success
```json
{
  "message": "Machine archived successfully"
}
```

---

## 🔄 Restore Machine

**POST** `/machines/{id}/restore`

Restores an archived machine. Owner or admin access required.

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | ✅ | Machine ID |

### Example Request
```bash
curl -X POST \
  -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/machines/1/restore"
```

### Response 200 - Success
```json
{
  "message": "Machine restored successfully"
}
```

---

## 🔐 Access Control

### Role-Based Permissions

| Operation | Customer | Engineer | Admin |
|-----------|----------|----------|-------|
| **List machines** | ✅ | ✅ | ✅ |
| **Search machines** | ✅ | ✅ | ✅ |
| **View machine details** | ✅ | ✅ | ✅ |
| **Create machine** | ✅ | ❌ | ✅ |
| **Update own machine** | ✅ | ❌ | ✅ |
| **Update any machine** | ❌ | ❌ | ✅ |
| **Archive own machine** | ✅ | ❌ | ✅ |
| **Archive any machine** | ❌ | ❌ | ✅ |
| **Delete machine** | ❌ | ❌ | ✅ |

### Ownership Rules

- **Customers** can only modify machines they own
- **Engineers** have read-only access to all machines
- **Admins** have full access to all machines

---

## 📊 Data Model

### Machine Object

```json
{
  "id": 1,
  "manufacturer": "string (2-100 chars)",
  "country": "string (2-100 chars)",
  "model": "string (1-100 chars)",
  "year": 2024,
  "description": "string (max 1000 chars)",
  "serial_number": "string (1-100 chars, unique)",
  "attachments": ["file1.pdf", "file2.jpg"],
  "archived": false,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

### Validation Rules

- **Manufacturer**: Required, 2-100 characters
- **Country**: Required, 2-100 characters  
- **Model**: Required, 1-100 characters
- **Year**: Required, between 1900 and current year + 1
- **Serial Number**: Required, 1-100 characters, must be unique
- **Description**: Optional, maximum 1000 characters
- **Attachments**: Optional array of file URLs

---

## ❌ Error Handling

### Common Error Responses

| Status Code | Error Type | Description |
|-------------|------------|-------------|
| `400` | Bad Request | Invalid input data or parameters |
| `401` | Unauthorized | Missing or invalid authentication token |
| `403` | Forbidden | Insufficient permissions for operation |
| `404` | Not Found | Machine not found |
| `409` | Conflict | Duplicate serial number |
| `500` | Internal Server Error | Server-side error |

### Error Response Format

```json
{
  "success": false,
  "error": "Error message describing what went wrong"
}
```

---

## 🧪 Testing Examples

### Complete Workflow Example

```bash
# 1. Create a machine
MACHINE_ID=$(curl -s -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "manufacturer": "ACME Manufacturing",
    "country": "Germany", 
    "model": "X1-2024",
    "year": 2024,
    "serial_number": "SN123456789",
    "description": "High-precision CNC machine"
  }' \
  "http://localhost:8080/api/v1/machines" | jq -r '.machine.id')

# 2. Get the machine
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/machines/$MACHINE_ID"

# 3. Update the machine
curl -X PUT \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"description": "Updated description"}' \
  "http://localhost:8080/api/v1/machines/$MACHINE_ID"

# 4. Search for machines
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/machines/search?q=CNC"

# 5. List machines with filters
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/machines?manufacturer=ACME&year_from=2020"

# 6. Archive the machine
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/machines/$MACHINE_ID/archive"

# 7. Restore the machine
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/machines/$MACHINE_ID/restore"
```

---

## 📝 Notes

- All timestamps are in ISO 8601 format (UTC)
- Pagination uses 1-based indexing
- Maximum page size is 100 items
- Search is case-insensitive and searches across multiple fields
- Archived machines are excluded from default listings unless explicitly requested
- Serial numbers must be unique across all machines in the system
- File attachments should be uploaded via the Files API first, then referenced by URL

---

*This documentation covers all available machine management endpoints in the Baimir Platform API v1.*
