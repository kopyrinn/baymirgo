# Requests API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Requests API manages repair requests created by customers for their machines. Engineers can view and respond to these requests with offers.

## Endpoints

### Get All Requests

**GET** `/requests`

Retrieves a paginated list of repair requests with filtering capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `status` (string, optional): Filter by status (pending, in_progress, completed, cancelled)
- `urgency` (string, optional): Filter by urgency (low, medium, high, critical)
- `priority` (string, optional): Filter by priority (low, medium, high, critical)
- `customer_id` (integer, optional): Filter by customer (admin only)
- `machine_id` (integer, optional): Filter by machine
- `search` (string, optional): Search in title and description
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)

**Response 200 - Success:**
```json
{
  "success": true,
  "requests": [
    {
      "id": 1,
      "customer_id": 1,
      "machine_id": 1,
      "title": "CNC Spindle Repair",
      "description": "Machine spindle making unusual noise during operation",
      "status": "pending",
      "urgency": "high",
      "priority": "high",
      "location": "Factory Floor A",
      "preferred_date": "2025-01-20T10:00:00Z",
      "created_at": "2025-01-15T10:00:00Z",
      "updated_at": "2025-01-15T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 8,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

### Get Request by ID

**GET** `/requests/{id}`

Retrieves a specific repair request by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Request ID

**Response 200 - Success:**
```json
{
  "success": true,
  "request": {
    "id": 1,
    "customer_id": 1,
    "machine_id": 1,
    "title": "CNC Spindle Repair",
    "description": "Machine spindle making unusual noise during operation. Started 3 days ago and getting worse.",
    "status": "pending",
    "urgency": "high",
    "priority": "high",
    "location": "Factory Floor A",
    "preferred_date": "2025-01-20T10:00:00Z",
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T10:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Request not found"
}
```

### Create Request

**POST** `/requests`

Creates a new repair request. Only customers and admins can create requests.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "customer_id": "integer (required for admin, auto-set for customers)",
  "machine_id": "integer (required)",
  "title": "string (required)",
  "description": "string (required)",
  "urgency": "string (required, enum: low|medium|high|critical)",
  "priority": "string (required, enum: low|medium|high|critical)",
  "location": "string (required)",
  "preferred_date": "string (optional, ISO 8601 datetime)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Request created successfully",
  "request": {
    "id": 2,
    "customer_id": 1,
    "machine_id": 1,
    "title": "Hydraulic System Maintenance",
    "description": "Regular maintenance required for hydraulic system",
    "status": "pending",
    "urgency": "medium",
    "priority": "medium",
    "location": "Workshop B",
    "preferred_date": "2025-01-25T14:00:00Z",
    "created_at": "2025-01-15T11:00:00Z",
    "updated_at": "2025-01-15T11:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: title is required"
}
```

**Response 403 - Machine Access Denied:**
```json
{
  "success": false,
  "error": "You don't have access to this machine"
}
```

### Update Request

**PUT** `/requests/{id}`

Updates an existing repair request. Only the customer who created it or admin can update.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Request ID

**Request Body:**
```json
{
  "title": "string (optional)",
  "description": "string (optional)",
  "urgency": "string (optional, enum: low|medium|high|critical)",
  "priority": "string (optional, enum: low|medium|high|critical)",
  "location": "string (optional)",
  "preferred_date": "string (optional, ISO 8601 datetime)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Request updated successfully",
  "request": {
    "id": 1,
    "customer_id": 1,
    "machine_id": 1,
    "title": "CNC Spindle Repair - Updated",
    "description": "Machine spindle making unusual noise. Urgency increased due to production impact.",
    "status": "pending",
    "urgency": "critical",
    "priority": "critical",
    "location": "Factory Floor A",
    "preferred_date": "2025-01-18T10:00:00Z",
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

### Update Request Status

**PUT** `/requests/{id}/status`

Updates the status of a repair request. Different roles have different permissions.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Request ID

**Request Body:**
```json
{
  "status": "string (required, enum: pending|in_progress|completed|cancelled)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Request status updated successfully",
  "request": {
    "id": 1,
    "customer_id": 1,
    "machine_id": 1,
    "title": "CNC Spindle Repair",
    "description": "Machine spindle making unusual noise during operation",
    "status": "in_progress",
    "urgency": "high",
    "priority": "high",
    "location": "Factory Floor A",
    "preferred_date": "2025-01-20T10:00:00Z",
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T13:00:00Z"
  }
}
```

**Response 400 - Invalid Status Transition:**
```json
{
  "success": false,
  "error": "Cannot change status from completed to pending"
}
```

### Delete Request

**DELETE** `/requests/{id}`

Soft deletes a repair request. Only the customer who created it or admin can delete.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Request ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Request deleted successfully"
}
```

**Response 400 - Cannot Delete:**
```json
{
  "success": false,
  "error": "Cannot delete request with accepted offers"
}
```

### Get Request Statistics

**GET** `/requests/stats`

Retrieves statistics about repair requests in the system.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "stats": {
    "total_requests": 45,
    "by_status": {
      "pending": 12,
      "in_progress": 8,
      "completed": 20,
      "cancelled": 5
    },
    "by_urgency": {
      "low": 10,
      "medium": 15,
      "high": 15,
      "critical": 5
    },
    "by_priority": {
      "low": 8,
      "medium": 18,
      "high": 14,
      "critical": 5
    },
    "average_completion_time_hours": 48.5,
    "requests_this_month": 12,
    "requests_last_month": 18
  }
}
```

## Request Status Flow

1. **pending** - Initial status when request is created
2. **in_progress** - Engineer has started working on the request
3. **completed** - Repair work has been completed
4. **cancelled** - Request has been cancelled

## Status Transition Rules

- **Customer**: pending → cancelled
- **Engineer**: pending → in_progress, in_progress → completed
- **Admin**: Any status transition allowed

## Error Codes

- `REQUEST_NOT_FOUND` - Request with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access request
- `VALIDATION_ERROR` - Request validation failed
- `INVALID_STATUS_TRANSITION` - Status change not allowed
- `MACHINE_NOT_ACCESSIBLE` - User doesn't have access to specified machine
- `CANNOT_DELETE_WITH_OFFERS` - Cannot delete request with accepted offers

## Urgency Levels

- `low` - Non-critical, can wait
- `medium` - Important but not urgent
- `high` - Urgent, affects production
- `critical` - Emergency, immediate attention required

## Priority Levels

- `low` - Low business impact
- `medium` - Medium business impact
- `high` - High business impact
- `critical` - Critical business impact

## Permissions

- **Customers**: Can create, view, update, and cancel their own requests
- **Engineers**: Can view all requests and update status to in_progress/completed
- **Admins**: Full access to all request operations

## Search and Filtering

The search functionality supports:
- Full-text search in title and description
- Filtering by multiple criteria simultaneously
- Date range filtering for created_at field
- Sorting by creation date, priority, urgency
