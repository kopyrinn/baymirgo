# Repair History API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Repair History API manages completed repair records, documenting work performed, parts used, costs, and recommendations for future maintenance.

## Endpoints

### Get All Repair Records

**GET** `/repair-histories`

Retrieves a paginated list of repair history records with filtering capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `machine_id` (integer, optional): Filter by machine
- `engineer_id` (integer, optional): Filter by engineer
- `customer_id` (integer, optional): Filter by customer (admin only)
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)
- `cost_min` (number, optional): Minimum cost filter
- `cost_max` (number, optional): Maximum cost filter
- `search` (string, optional): Search in work description and recommendations

**Response 200 - Success:**
```json
{
  "success": true,
  "repair_histories": [
    {
      "id": 1,
      "request_id": 1,
      "machine_id": 1,
      "engineer_id": 2,
      "work_description": "Complete spindle bearing replacement and calibration",
      "parts_used": "Spindle bearings (2x), Seals (4x), Lubricant",
      "labor_hours": 16.5,
      "parts_cost": 8000.00,
      "labor_cost": 7000.00,
      "total_cost": 15000.00,
      "currency": "KZT",
      "work_date": "2025-01-18T09:00:00Z",
      "completion_date": "2025-01-19T17:00:00Z",
      "recommendations": "Schedule regular maintenance every 6 months",
      "created_at": "2025-01-19T18:00:00Z",
      "updated_at": "2025-01-19T18:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 12,
    "total_pages": 2,
    "has_next": true,
    "has_prev": false
  }
}
```

### Get Repair Record by ID

**GET** `/repair-histories/{id}`

Retrieves a specific repair history record by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Repair history ID

**Response 200 - Success:**
```json
{
  "success": true,
  "repair_history": {
    "id": 1,
    "request_id": 1,
    "machine_id": 1,
    "engineer_id": 2,
    "work_description": "Complete spindle bearing replacement and calibration. Removed old bearings, cleaned spindle housing, installed new precision bearings, applied proper lubrication, and performed full calibration test.",
    "parts_used": "Spindle bearings SKF 7020 (2x), Oil seals 45x65x10 (4x), High-temp lubricant 500ml",
    "labor_hours": 16.5,
    "parts_cost": 8000.00,
    "labor_cost": 7000.00,
    "total_cost": 15000.00,
    "currency": "KZT",
    "work_date": "2025-01-18T09:00:00Z",
    "completion_date": "2025-01-19T17:00:00Z",
    "recommendations": "Schedule regular maintenance every 6 months. Monitor spindle temperature during operation. Replace lubricant every 3 months.",
    "created_at": "2025-01-19T18:00:00Z",
    "updated_at": "2025-01-19T18:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Repair history record not found"
}
```

### Create Repair Record

**POST** `/repair-histories`

Creates a new repair history record. Only engineers and admins can create records.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "request_id": "integer (required)",
  "machine_id": "integer (required)",
  "work_description": "string (required)",
  "parts_used": "string (optional)",
  "labor_hours": "number (required, positive)",
  "parts_cost": "number (optional, positive, default: 0)",
  "labor_cost": "number (required, positive)",
  "currency": "string (optional, default: KZT)",
  "work_date": "string (required, ISO 8601 datetime)",
  "completion_date": "string (required, ISO 8601 datetime)",
  "recommendations": "string (optional)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Repair history record created successfully",
  "repair_history": {
    "id": 2,
    "request_id": 2,
    "machine_id": 2,
    "engineer_id": 2,
    "work_description": "Hydraulic system maintenance and filter replacement",
    "parts_used": "Hydraulic filter HF-35, Hydraulic oil 20L",
    "labor_hours": 4.0,
    "parts_cost": 2500.00,
    "labor_cost": 3000.00,
    "total_cost": 5500.00,
    "currency": "KZT",
    "work_date": "2025-01-20T10:00:00Z",
    "completion_date": "2025-01-20T14:00:00Z",
    "recommendations": "Replace hydraulic filter every 6 months",
    "created_at": "2025-01-20T15:00:00Z",
    "updated_at": "2025-01-20T15:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: work_description is required"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "Only engineers can create repair records"
}
```

### Update Repair Record

**PUT** `/repair-histories/{id}`

Updates an existing repair history record. Only the engineer who created it or admin can update.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Repair history ID

**Request Body:**
```json
{
  "work_description": "string (optional)",
  "parts_used": "string (optional)",
  "labor_hours": "number (optional, positive)",
  "parts_cost": "number (optional, positive)",
  "labor_cost": "number (optional, positive)",
  "completion_date": "string (optional, ISO 8601 datetime)",
  "recommendations": "string (optional)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Repair history record updated successfully",
  "repair_history": {
    "id": 1,
    "request_id": 1,
    "machine_id": 1,
    "engineer_id": 2,
    "work_description": "Complete spindle bearing replacement, calibration, and performance testing",
    "parts_used": "Spindle bearings SKF 7020 (2x), Oil seals 45x65x10 (4x), High-temp lubricant 500ml",
    "labor_hours": 18.0,
    "parts_cost": 8000.00,
    "labor_cost": 8000.00,
    "total_cost": 16000.00,
    "currency": "KZT",
    "work_date": "2025-01-18T09:00:00Z",
    "completion_date": "2025-01-19T19:00:00Z",
    "recommendations": "Schedule regular maintenance every 6 months. Monitor spindle temperature. Replace lubricant every 3 months.",
    "created_at": "2025-01-19T18:00:00Z",
    "updated_at": "2025-01-20T10:00:00Z"
  }
}
```

### Delete Repair Record

**DELETE** `/repair-histories/{id}`

Soft deletes a repair history record. Only the engineer who created it or admin can delete.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Repair history ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Repair history record deleted successfully"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "You don't have permission to delete this record"
}
```

### Get Repair History by Machine

**GET** `/machines/{machine_id}/repair-histories`

Retrieves all repair history records for a specific machine.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `machine_id` (integer, required): Machine ID

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)

**Response 200 - Success:**
```json
{
  "success": true,
  "repair_histories": [
    {
      "id": 1,
      "request_id": 1,
      "machine_id": 1,
      "engineer_id": 2,
      "work_description": "Complete spindle bearing replacement and calibration",
      "parts_used": "Spindle bearings (2x), Seals (4x), Lubricant",
      "labor_hours": 16.5,
      "parts_cost": 8000.00,
      "labor_cost": 7000.00,
      "total_cost": 15000.00,
      "currency": "KZT",
      "work_date": "2025-01-18T09:00:00Z",
      "completion_date": "2025-01-19T17:00:00Z",
      "recommendations": "Schedule regular maintenance every 6 months",
      "created_at": "2025-01-19T18:00:00Z",
      "updated_at": "2025-01-19T18:00:00Z"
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

### Get Repair Statistics

**GET** `/repair-histories/stats`

Retrieves statistics about repair history records.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "stats": {
    "total_repairs": 45,
    "total_cost": 675000.00,
    "average_cost": 15000.00,
    "average_labor_hours": 12.5,
    "repairs_this_month": 8,
    "repairs_last_month": 12,
    "top_engineers": [
      {
        "engineer_id": 2,
        "engineer_name": "John Engineer",
        "repair_count": 15,
        "total_revenue": 225000.00
      }
    ],
    "cost_breakdown": {
      "parts_cost": 337500.00,
      "labor_cost": 337500.00
    },
    "by_machine_type": {
      "CNC": 20,
      "Lathe": 15,
      "Mill": 10
    }
  }
}
```

## Cost Calculation

- `total_cost` is automatically calculated as `parts_cost + labor_cost`
- All costs are stored in the specified currency (default: KZT)
- Labor cost is typically calculated as `labor_hours * hourly_rate`
- Parts cost includes all materials and components used

## Error Codes

- `REPAIR_HISTORY_NOT_FOUND` - Record with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access record
- `VALIDATION_ERROR` - Request validation failed
- `INVALID_DATES` - Work date cannot be after completion date
- `MACHINE_NOT_FOUND` - Associated machine not found
- `REQUEST_NOT_FOUND` - Associated request not found

## Permissions

- **Engineers**: Can create, view, and update their own repair records
- **Customers**: Can view repair records for their machines
- **Admins**: Full access to all repair history operations

## Data Retention

- Repair history records are permanently stored for audit purposes
- Soft deletion preserves records for historical analysis
- Records older than 7 years may be archived to separate storage
