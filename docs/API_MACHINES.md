# Machines API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Machines API provides endpoints for managing industrial machines and equipment. Customers can register their machines, while engineers can view machine details for repair purposes.

## Endpoints

### Get All Machines

**GET** `/machines`

Retrieves a paginated list of machines with filtering and search capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `type` (string, optional): Filter by machine type
- `manufacturer` (string, optional): Filter by manufacturer
- `country` (string, optional): Filter by country
- `year_from` (integer, optional): Filter by minimum year
- `year_to` (integer, optional): Filter by maximum year
- `search` (string, optional): Search in name, type, manufacturer
- `is_archived` (boolean, optional): Include archived machines (default: false)
- `owner_id` (integer, optional): Filter by owner (admin only)

**Response 200 - Success:**
```json
{
  "success": true,
  "machines": [
    {
      "id": 1,
      "owner_id": 1,
      "name": "CNC Machine Model X",
      "type": "CNC",
      "manufacturer": "TechCorp",
      "model": "TC-2024",
      "serial_number": "TC2024001",
      "year": 2024,
      "country": "Kazakhstan",
      "location": "Factory Floor A",
      "description": "High-precision CNC machine for metal processing",
      "specifications": "{\"power\": \"15kW\", \"weight\": \"2500kg\"}",
      "is_archived": false,
      "created_at": "2025-01-15T10:00:00Z",
      "updated_at": "2025-01-15T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 15,
    "total_pages": 2,
    "has_next": true,
    "has_prev": false
  }
}
```

### Get Machine by ID

**GET** `/machines/{id}`

Retrieves a specific machine by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Machine ID

**Response 200 - Success:**
```json
{
  "success": true,
  "machine": {
    "id": 1,
    "owner_id": 1,
    "name": "CNC Machine Model X",
    "type": "CNC",
    "manufacturer": "TechCorp",
    "model": "TC-2024",
    "serial_number": "TC2024001",
    "year": 2024,
    "country": "Kazakhstan",
    "location": "Factory Floor A",
    "description": "High-precision CNC machine for metal processing",
    "specifications": "{\"power\": \"15kW\", \"weight\": \"2500kg\"}",
    "is_archived": false,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T10:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Machine not found"
}
```

### Create Machine

**POST** `/machines`

Creates a new machine record. Only customers and admins can create machines.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "string (required)",
  "type": "string (required)",
  "manufacturer": "string (required)",
  "model": "string (required)",
  "serial_number": "string (required, unique)",
  "year": "integer (required, 1900-current year)",
  "country": "string (required)",
  "location": "string (required)",
  "description": "string (optional)",
  "specifications": "string (optional, JSON format)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Machine created successfully",
  "machine": {
    "id": 2,
    "owner_id": 1,
    "name": "Lathe Machine Pro",
    "type": "Lathe",
    "manufacturer": "MachineWorks",
    "model": "MW-L500",
    "serial_number": "MW500001",
    "year": 2023,
    "country": "Kazakhstan",
    "location": "Workshop B",
    "description": "Professional lathe machine for precision work",
    "specifications": "{\"max_diameter\": \"500mm\", \"power\": \"10kW\"}",
    "is_archived": false,
    "created_at": "2025-01-15T11:00:00Z",
    "updated_at": "2025-01-15T11:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: serial number is required"
}
```

**Response 409 - Duplicate Serial Number:**
```json
{
  "success": false,
  "error": "Machine with this serial number already exists"
}
```

### Update Machine

**PUT** `/machines/{id}`

Updates an existing machine. Only the owner or admin can update a machine.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Machine ID

**Request Body:**
```json
{
  "name": "string (optional)",
  "type": "string (optional)",
  "manufacturer": "string (optional)",
  "model": "string (optional)",
  "year": "integer (optional, 1900-current year)",
  "location": "string (optional)",
  "description": "string (optional)",
  "specifications": "string (optional, JSON format)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Machine updated successfully",
  "machine": {
    "id": 1,
    "owner_id": 1,
    "name": "CNC Machine Model X Updated",
    "type": "CNC",
    "manufacturer": "TechCorp",
    "model": "TC-2024",
    "serial_number": "TC2024001",
    "year": 2024,
    "country": "Kazakhstan",
    "location": "Factory Floor B",
    "description": "Updated high-precision CNC machine",
    "specifications": "{\"power\": \"18kW\", \"weight\": \"2500kg\"}",
    "is_archived": false,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

### Delete Machine

**DELETE** `/machines/{id}`

Soft deletes a machine. Only the owner or admin can delete a machine.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Machine ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Machine deleted successfully"
}
```

**Response 400 - Has Active Requests:**
```json
{
  "success": false,
  "error": "Cannot delete machine with active repair requests"
}
```

### Archive/Unarchive Machine

**PUT** `/machines/{id}/archive`

Archives or unarchives a machine. Only the owner or admin can archive a machine.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Machine ID

**Request Body:**
```json
{
  "is_archived": "boolean (required)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Machine archived successfully",
  "machine": {
    "id": 1,
    "owner_id": 1,
    "name": "CNC Machine Model X",
    "type": "CNC",
    "manufacturer": "TechCorp",
    "model": "TC-2024",
    "serial_number": "TC2024001",
    "year": 2024,
    "country": "Kazakhstan",
    "location": "Factory Floor A",
    "description": "High-precision CNC machine for metal processing",
    "specifications": "{\"power\": \"15kW\", \"weight\": \"2500kg\"}",
    "is_archived": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

### Get Machine Statistics

**GET** `/machines/stats`

Retrieves statistics about machines in the system.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "stats": {
    "total_machines": 25,
    "active_machines": 22,
    "archived_machines": 3,
    "by_type": {
      "CNC": 10,
      "Lathe": 8,
      "Mill": 5,
      "Press": 2
    },
    "by_country": {
      "Kazakhstan": 15,
      "Russia": 7,
      "China": 3
    },
    "by_year": {
      "2024": 8,
      "2023": 12,
      "2022": 5
    },
    "average_age": 2.5
  }
}
```

## Error Codes

- `MACHINE_NOT_FOUND` - Machine with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access machine
- `VALIDATION_ERROR` - Request validation failed
- `SERIAL_NUMBER_EXISTS` - Serial number already in use
- `HAS_ACTIVE_REQUESTS` - Cannot delete machine with active requests

## Machine Types

Common machine types include:
- `CNC` - Computer Numerical Control machines
- `Lathe` - Turning machines
- `Mill` - Milling machines
- `Press` - Pressing machines
- `Drill` - Drilling machines
- `Grinder` - Grinding machines
- `Welder` - Welding equipment
- `Other` - Other industrial equipment

## Permissions

- **Customers**: Can create, view, update, and delete their own machines
- **Engineers**: Can view all machines for repair purposes
- **Admins**: Full access to all machine operations
