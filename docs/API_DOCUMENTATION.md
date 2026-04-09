# Baimir Platform API Documentation

## Overview

Baimir is a platform that connects factory owners with engineers for machine repair services. This API provides comprehensive functionality for managing users, machines, repair requests, offers, messages, files, notifications, and reports.

**Base URL:** `http://localhost:8080/api/v1`

**Authentication:** Bearer Token (JWT)

## Table of Contents

1. [Authentication](#authentication)
2. [Users](#users)
3. [Machines](#machines)
4. [Requests](#requests)
5. [Offers](#offers)
6. [Messages](#messages)
7. [Repair History](#repair-history)
8. [Files](#files)
9. [Notifications](#notifications)
10. [Reports](#reports)
11. [Error Handling](#error-handling)
12. [Rate Limiting](#rate-limiting)

## Authentication

### Register User
```http
POST /auth/register
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123",
  "name": "John",
  "surname": "Doe",
  "role": "customer", // "customer", "engineer", "admin"
  "phone": "+7-777-123-4567"
}
```

**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John",
    "surname": "Doe",
    "role": "customer",
    "phone": "+7-777-123-4567",
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

### Login
```http
POST /auth/login
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 3600
  },
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John",
    "surname": "Doe",
    "role": "customer"
  }
}
```

### Refresh Token
```http
POST /auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Logout
```http
POST /auth/logout
Authorization: Bearer <access_token>
```

## Users

### Get All Users
```http
GET /users
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 10)
- `role` (string): Filter by role
- `search` (string): Search by name, surname, or email

**Response:**
```json
{
  "success": true,
  "users": [
    {
      "id": 1,
      "email": "user@example.com",
      "name": "John",
      "surname": "Doe",
      "role": "customer",
      "phone": "+7-777-123-4567",
      "is_active": true,
      "created_at": "2025-01-15T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1
  }
}
```

### Get User by ID
```http
GET /users/{id}
Authorization: Bearer <access_token>
```

### Update User
```http
PUT /users/{id}
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "name": "John Updated",
  "surname": "Doe Updated",
  "phone": "+7-777-123-4568"
}
```

### Delete User
```http
DELETE /users/{id}
Authorization: Bearer <access_token>
```

### Get User Profile
```http
GET /users/profile
Authorization: Bearer <access_token>
```

### Update User Profile
```http
PUT /users/profile
Authorization: Bearer <access_token>
```

### Update User Role (Admin only)
```http
PUT /users/{id}/role
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "role": "engineer"
}
```

## Machines

### Get All Machines
```http
GET /machines
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `type` (string): Filter by machine type
- `manufacturer` (string): Filter by manufacturer
- `country` (string): Filter by country
- `year_from`, `year_to` (int): Filter by year range
- `search` (string): Search in name, type, manufacturer
- `is_archived` (bool): Include archived machines

### Create Machine
```http
POST /machines
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "name": "CNC Machine Model X",
  "type": "CNC",
  "manufacturer": "TechCorp",
  "model": "TC-2024",
  "serial_number": "TC2024001",
  "year": 2024,
  "country": "Kazakhstan",
  "location": "Factory Floor A",
  "description": "High-precision CNC machine for metal processing"
}
```

### Get Machine by ID
```http
GET /machines/{id}
Authorization: Bearer <access_token>
```

### Update Machine
```http
PUT /machines/{id}
Authorization: Bearer <access_token>
```

### Delete Machine
```http
DELETE /machines/{id}
Authorization: Bearer <access_token>
```

### Archive Machine
```http
PUT /machines/{id}/archive
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "is_archived": true
}
```

### Get Machine Statistics
```http
GET /machines/stats
Authorization: Bearer <access_token>
```

## Requests

### Get All Requests
```http
GET /requests
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `status` (string): Filter by status
- `priority` (string): Filter by priority
- `urgency` (string): Filter by urgency
- `customer_id` (int): Filter by customer
- `machine_id` (int): Filter by machine
- `search` (string): Search in title, description

### Create Request
```http
POST /requests
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "customer_id": 1,
  "machine_id": 1,
  "title": "CNC Spindle Repair",
  "description": "Machine spindle making unusual noise and vibrating",
  "urgency": "high",
  "priority": "high",
  "location": "Factory Floor A",
  "preferred_date": "2025-01-20T10:00:00Z"
}
```

### Get Request by ID
```http
GET /requests/{id}
Authorization: Bearer <access_token>
```

### Update Request
```http
PUT /requests/{id}
Authorization: Bearer <access_token>
```

### Delete Request
```http
DELETE /requests/{id}
Authorization: Bearer <access_token>
```

### Update Request Status
```http
PUT /requests/{id}/status
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "status": "in_progress"
}
```

### Get Request Statistics
```http
GET /requests/stats
Authorization: Bearer <access_token>
```

## Offers

### Get All Offers
```http
GET /offers
Authorization: Bearer <access_token>
```

### Create Offer
```http
POST /offers
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "request_id": 1,
  "price": 15000.00,
  "estimated_duration": 480,
  "description": "Complete spindle replacement and bearing maintenance",
  "proposed_date": "2025-01-22T09:00:00Z"
}
```

### Get Offer by ID
```http
GET /offers/{id}
Authorization: Bearer <access_token>
```

### Update Offer
```http
PUT /offers/{id}
Authorization: Bearer <access_token>
```

### Delete Offer
```http
DELETE /offers/{id}
Authorization: Bearer <access_token>
```

### Update Offer Status
```http
PUT /offers/{id}/status
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "status": "accepted"
}
```

### Get Offer Statistics
```http
GET /offers/stats
Authorization: Bearer <access_token>
```

## Messages

### Get All Messages
```http
GET /messages
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `request_id` (int): Filter by request
- `sender_id` (int): Filter by sender
- `receiver_id` (int): Filter by receiver
- `type` (string): Filter by message type
- `is_read` (bool): Filter by read status

### Send Message
```http
POST /messages
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "request_id": 1,
  "receiver_id": 2,
  "type": "text",
  "content": "Hello! When can you start the repair work?"
}
```

### Get Message by ID
```http
GET /messages/{id}
Authorization: Bearer <access_token>
```

### Update Message
```http
PUT /messages/{id}
Authorization: Bearer <access_token>
```

### Delete Message
```http
DELETE /messages/{id}
Authorization: Bearer <access_token>
```

### Mark Message as Read
```http
PUT /messages/{id}/read
Authorization: Bearer <access_token>
```

### Get Message Statistics
```http
GET /messages/stats
Authorization: Bearer <access_token>
```

## Repair History

### Get All Repair Records
```http
GET /repair-histories
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `status` (string): Filter by status
- `priority` (string): Filter by priority
- `engineer_id` (int): Filter by engineer
- `machine_id` (int): Filter by machine
- `request_id` (int): Filter by request
- `search` (string): Search in title, description

### Create Repair Record
```http
POST /repair-histories
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "request_id": 1,
  "engineer_id": 2,
  "machine_id": 1,
  "title": "CNC Spindle Repair",
  "description": "Complete spindle replacement and maintenance",
  "priority": "high",
  "start_date": "2025-01-22T09:00:00Z",
  "estimated_duration": 480,
  "parts_used": ["Spindle bearing set", "Lubricant", "Seals"],
  "labor_hours": 8.0,
  "parts_cost": 5000.00,
  "labor_cost": 10000.00,
  "total_cost": 15000.00,
  "work_performed": "Complete spindle overhaul and calibration",
  "recommendations": "Schedule regular maintenance every 6 months"
}
```

### Get Repair Record by ID
```http
GET /repair-histories/{id}
Authorization: Bearer <access_token>
```

### Update Repair Record
```http
PUT /repair-histories/{id}
Authorization: Bearer <access_token>
```

### Delete Repair Record
```http
DELETE /repair-histories/{id}
Authorization: Bearer <access_token>
```

### Update Repair Status
```http
PUT /repair-histories/{id}/status
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "status": "completed"
}
```

### Complete Repair
```http
POST /repair-histories/{id}/complete
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "actual_duration": 450,
  "final_cost": 14500.00,
  "completion_notes": "Repair completed successfully, machine tested and calibrated"
}
```

### Get Repair Statistics
```http
GET /repair-histories/stats
Authorization: Bearer <access_token>
```

### Get Cost Summary
```http
GET /repair-histories/cost-summary
Authorization: Bearer <access_token>
```

### Get Repair Histories by Request
```http
GET /requests/{id}/repair-histories
Authorization: Bearer <access_token>
```

## Files

### Get All Files
```http
GET /files
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `entity_type` (string): Filter by entity type
- `entity_id` (int): Filter by entity ID
- `file_type` (string): Filter by file type
- `search` (string): Search in filename, description

### Upload File
```http
POST /files
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

**Form Data:**
- `file`: File to upload
- `entity_type`: Entity type (request, machine, repair, etc.)
- `entity_id`: Entity ID
- `description`: File description

**Response:**
```json
{
  "success": true,
  "message": "File uploaded successfully",
  "file": {
    "id": 1,
    "filename": "repair_photo.jpg",
    "original_filename": "machine_photo.jpg",
    "file_path": "uploads/2025/01/15/uuid-filename.jpg",
    "file_size": 1024000,
    "file_type": "image",
    "mime_type": "image/jpeg",
    "entity_type": "request",
    "entity_id": 1,
    "description": "Machine damage photo",
    "uploaded_by": 1,
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

### Get File by ID
```http
GET /files/{id}
Authorization: Bearer <access_token>
```

### Download File
```http
GET /files/{id}/download
Authorization: Bearer <access_token>
```

**Response:** Returns presigned URL for file download

### Delete File
```http
DELETE /files/{id}
Authorization: Bearer <access_token>
```

### Get File Statistics
```http
GET /files/stats
Authorization: Bearer <access_token>
```

## Notifications

### Get All Notifications
```http
GET /notifications
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `type` (string): Filter by notification type
- `status` (string): Filter by status
- `priority` (string): Filter by priority
- `entity_type` (string): Filter by entity type
- `is_read` (bool): Filter by read status

### Create Notification
```http
POST /notifications
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "user_id": 1,
  "title": "Repair Completed",
  "message": "Your CNC machine repair has been completed successfully",
  "type": "success",
  "priority": "normal",
  "entity_type": "repair",
  "entity_id": 1,
  "action_url": "/repairs/1",
  "action_text": "View Details",
  "expires_at": "2025-02-15T10:00:00Z"
}
```

### Get Notification by ID
```http
GET /notifications/{id}
Authorization: Bearer <access_token>
```

### Update Notification
```http
PUT /notifications/{id}
Authorization: Bearer <access_token>
```

### Delete Notification
```http
DELETE /notifications/{id}
Authorization: Bearer <access_token>
```

### Mark Notification as Read
```http
PUT /notifications/{id}/read
Authorization: Bearer <access_token>
```

### Mark All Notifications as Read
```http
PUT /notifications/mark-all-read
Authorization: Bearer <access_token>
```

### Get Notification Statistics
```http
GET /notifications/stats
Authorization: Bearer <access_token>
```

### Get User Notifications
```http
GET /user-notifications/{user_id}
Authorization: Bearer <access_token>
```

### Get Unread Count
```http
GET /user-notifications/{user_id}/unread/count
Authorization: Bearer <access_token>
```

## Reports

### Get All Reports
```http
GET /reports
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page`, `limit`: Pagination
- `type` (string): Filter by report type
- `status` (string): Filter by status
- `format` (string): Filter by format
- `created_by` (int): Filter by creator
- `search` (string): Search in name, description

### Create Report
```http
POST /reports
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "name": "Monthly Repair Report",
  "description": "Summary of all repairs completed this month",
  "type": "repairs",
  "format": "json",
  "parameters": "{\"month\": \"2025-01\", \"include_costs\": true}",
  "query": "SELECT * FROM repair_history WHERE created_at >= '2025-01-01T00:00:00Z'",
  "expires_at": "2025-02-15T10:00:00Z"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Report created successfully",
  "report": {
    "id": 1,
    "name": "Monthly Repair Report",
    "description": "Summary of all repairs completed this month",
    "type": "repairs",
    "status": "pending",
    "format": "json",
    "created_by": 1,
    "parameters": "{\"month\": \"2025-01\", \"include_costs\": true}",
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

### Get Report by ID
```http
GET /reports/{id}
Authorization: Bearer <access_token>
```

### Update Report
```http
PUT /reports/{id}
Authorization: Bearer <access_token>
```

### Delete Report
```http
DELETE /reports/{id}
Authorization: Bearer <access_token>
```

### Generate Report
```http
POST /reports/{id}/generate
Authorization: Bearer <access_token>
```

### Cancel Report
```http
POST /reports/{id}/cancel
Authorization: Bearer <access_token>
```

### Download Report
```http
GET /reports/{id}/download
Authorization: Bearer <access_token>
```

**Response:** Returns presigned URL for report download

### Update Report Status (Admin only)
```http
PUT /reports/{id}/status
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "status": "failed",
  "error_msg": "report generation timed out"
}
```

### Get Report Statistics
```http
GET /reports/stats
Authorization: Bearer <access_token>
```

### Cleanup Expired Reports (Admin only)
```http
DELETE /reports/cleanup/expired
Authorization: Bearer <access_token>
```

### Cleanup Old Reports (Admin only)
```http
DELETE /reports/cleanup/old
Authorization: Bearer <access_token>
```

### Get User Reports
```http
GET /user-reports/{user_id}
Authorization: Bearer <access_token>
```

## Predefined Reports

### Create Requests Report
```http
POST /predefined-reports/requests
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "format": "csv",
  "parameters": "{\"status\": \"completed\", \"date_from\": \"2025-01-01\"}"
}
```

### Create Offers Report
```http
POST /predefined-reports/offers
Authorization: Bearer <access_token>
```

### Create Repairs Report
```http
POST /predefined-reports/repairs
Authorization: Bearer <access_token>
```

### Create Revenue Report (Admin only)
```http
POST /predefined-reports/revenue
Authorization: Bearer <access_token>
```

### Create Performance Report (Admin only)
```http
POST /predefined-reports/performance
Authorization: Bearer <access_token>
```

## Error Handling

### Standard Error Response
```json
{
  "success": false,
  "error": "Error message",
  "details": "Detailed error description",
  "code": "ERROR_CODE"
}
```

### HTTP Status Codes

- **200 OK**: Request successful
- **201 Created**: Resource created successfully
- **400 Bad Request**: Invalid request data
- **401 Unauthorized**: Authentication required
- **403 Forbidden**: Access denied
- **404 Not Found**: Resource not found
- **409 Conflict**: Resource already exists
- **422 Unprocessable Entity**: Validation error
- **429 Too Many Requests**: Rate limit exceeded
- **500 Internal Server Error**: Server error

### Common Error Codes

- `VALIDATION_ERROR`: Request validation failed
- `AUTHENTICATION_REQUIRED`: Valid authentication token required
- `ACCESS_DENIED`: Insufficient permissions
- `RESOURCE_NOT_FOUND`: Requested resource not found
- `RESOURCE_CONFLICT`: Resource already exists
- `RATE_LIMIT_EXCEEDED`: Too many requests
- `FILE_TOO_LARGE`: Uploaded file exceeds size limit
- `INVALID_FILE_TYPE`: Unsupported file type

### Validation Errors
```json
{
  "success": false,
  "error": "Validation error",
  "details": "Key: 'User.Email' Error:Field validation for 'Email' failed on the 'email' tag",
  "code": "VALIDATION_ERROR"
}
```

## Rate Limiting

The API implements rate limiting to ensure fair usage:

- **Authentication endpoints**: 5 requests per minute per IP
- **File upload endpoints**: 10 requests per minute per user
- **General endpoints**: 100 requests per minute per user

Rate limit headers are included in responses:
- `X-RateLimit-Limit`: Request limit per window
- `X-RateLimit-Remaining`: Remaining requests in current window
- `X-RateLimit-Reset`: Time when the rate limit resets

## Data Models

### User
```json
{
  "id": 1,
  "email": "user@example.com",
  "name": "John",
  "surname": "Doe",
  "role": "customer",
  "phone": "+7-777-123-4567",
  "is_active": true,
  "created_at": "2025-01-15T10:00:00Z",
  "updated_at": "2025-01-15T10:00:00Z"
}
```

### Machine
```json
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
  "description": "High-precision CNC machine",
  "specifications": "{\"power\": \"15kW\", \"weight\": \"2500kg\"}",
  "is_archived": false,
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Request
```json
{
  "id": 1,
  "customer_id": 1,
  "machine_id": 1,
  "title": "CNC Spindle Repair",
  "description": "Machine spindle making unusual noise",
  "status": "open",
  "priority": "high",
  "urgency": "high",
  "location": "Factory Floor A",
  "preferred_date": "2025-01-20T10:00:00Z",
  "attachments": ["photo1.jpg", "video1.mp4"],
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Offer
```json
{
  "id": 1,
  "request_id": 1,
  "engineer_id": 2,
  "price": 15000.00,
  "estimated_duration": 480,
  "description": "Complete spindle replacement",
  "proposed_date": "2025-01-22T09:00:00Z",
  "status": "pending",
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Message
```json
{
  "id": 1,
  "request_id": 1,
  "sender_id": 1,
  "receiver_id": 2,
  "type": "text",
  "content": "Hello! When can you start the repair?",
  "attachments": null,
  "is_read": false,
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Repair History
```json
{
  "id": 1,
  "request_id": 1,
  "engineer_id": 2,
  "machine_id": 1,
  "title": "CNC Spindle Repair",
  "description": "Complete spindle replacement",
  "status": "completed",
  "priority": "high",
  "start_date": "2025-01-22T09:00:00Z",
  "end_date": "2025-01-22T17:00:00Z",
  "estimated_duration": 480,
  "actual_duration": 450,
  "parts_used": ["Spindle bearing set", "Lubricant"],
  "labor_hours": 8.0,
  "parts_cost": 5000.00,
  "labor_cost": 10000.00,
  "total_cost": 15000.00,
  "work_performed": "Complete spindle overhaul",
  "recommendations": "Regular maintenance every 6 months",
  "created_at": "2025-01-22T09:00:00Z"
}
```

### File
```json
{
  "id": 1,
  "filename": "repair_photo.jpg",
  "original_filename": "machine_photo.jpg",
  "file_path": "uploads/2025/01/15/uuid-filename.jpg",
  "file_size": 1024000,
  "file_type": "image",
  "mime_type": "image/jpeg",
  "entity_type": "request",
  "entity_id": 1,
  "description": "Machine damage photo",
  "uploaded_by": 1,
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Notification
```json
{
  "id": 1,
  "user_id": 1,
  "title": "Repair Completed",
  "message": "Your CNC machine repair has been completed",
  "type": "success",
  "status": "unread",
  "priority": "normal",
  "entity_type": "repair",
  "entity_id": 1,
  "action_url": "/repairs/1",
  "action_text": "View Details",
  "metadata": "{\"repair_cost\": 15000}",
  "expires_at": "2025-02-15T10:00:00Z",
  "created_at": "2025-01-15T10:00:00Z"
}
```

### Report
```json
{
  "id": 1,
  "name": "Monthly Repair Report",
  "description": "Summary of all repairs",
  "type": "repairs",
  "status": "completed",
  "format": "pdf",
  "created_by": 1,
  "parameters": "{\"month\": \"2025-01\"}",
  "query": "SELECT * FROM repair_histories WHERE...",
  "file_path": "reports/2025/01/monthly-repair.pdf",
  "file_size": 2048000,
  "record_count": 150,
  "started_at": "2025-01-15T10:00:00Z",
  "completed_at": "2025-01-15T10:05:00Z",
  "expires_at": "2025-02-15T10:00:00Z",
  "created_at": "2025-01-15T10:00:00Z"
}
```

## Usage Examples

### Complete Workflow Example

1. **Register and Login**
```bash
# Register customer
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@example.com",
    "password": "CustomerPass123",
    "name": "John",
    "surname": "Customer",
    "role": "customer",
    "phone": "+7-777-123-4567"
  }'

# Login
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "customer@example.com", "password": "CustomerPass123"}' \
  | jq -r '.tokens.access_token')
```

2. **Create Machine**
```bash
MACHINE_ID=$(curl -X POST http://localhost:8080/api/v1/machines \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CNC Machine Model X",
    "type": "CNC",
    "manufacturer": "TechCorp",
    "model": "TC-2024",
    "serial_number": "TC2024001",
    "year": 2024,
    "country": "Kazakhstan",
    "location": "Factory Floor A"
  }' | jq -r '.machine.id')
```

3. **Create Repair Request**
```bash
REQUEST_ID=$(curl -X POST http://localhost:8080/api/v1/requests \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 1,
    "machine_id": '$MACHINE_ID',
    "title": "CNC Spindle Repair",
    "description": "Machine spindle making unusual noise",
    "urgency": "high",
    "priority": "high",
    "location": "Factory Floor A",
    "preferred_date": "2025-01-20T10:00:00Z"
  }' | jq -r '.request.id')
```

4. **Upload Photo**
```bash
curl -X POST http://localhost:8080/api/v1/files \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@machine_photo.jpg" \
  -F "entity_type=request" \
  -F "entity_id=$REQUEST_ID" \
  -F "description=Machine damage photo"
```

## Enums and Constants

### User Roles
- `customer`: Factory owner who needs repairs
- `engineer`: Repair specialist
- `admin`: System administrator

### Request Status
- `open`: New request, waiting for offers
- `in_progress`: Repair work in progress
- `completed`: Repair completed
- `cancelled`: Request cancelled

### Request Priority/Urgency
- `low`: Non-critical
- `normal`: Standard priority
- `high`: High priority
- `critical`: Emergency repair needed

### Offer Status
- `pending`: Waiting for customer response
- `accepted`: Offer accepted by customer
- `rejected`: Offer rejected by customer
- `withdrawn`: Offer withdrawn by engineer

### Message Types
- `text`: Plain text message
- `image`: Image attachment
- `document`: Document attachment
- `system`: System-generated message

### Notification Types
- `info`: Informational notification
- `warning`: Warning notification
- `error`: Error notification
- `success`: Success notification
- `request`: New request notification
- `offer`: New offer notification
- `message`: New message notification
- `repair`: Repair-related notification
- `system`: System notification

### Report Types
- `requests`: Repair requests report
- `offers`: Engineer offers report
- `repairs`: Completed repairs report
- `machines`: Machine inventory report
- `users`: User activity report
- `revenue`: Revenue analysis report
- `performance`: Performance metrics report
- `custom`: Custom query report

### Report Formats
- `json`: JSON format
- `csv`: CSV format
- `pdf`: PDF format
- `xlsx`: Excel format

### File Types
- `image`: Image files (jpg, png, gif)
- `document`: Document files (pdf, doc, docx)
- `video`: Video files (mp4, avi, mov)
- `other`: Other file types

## Security Considerations

1. **Authentication**: All endpoints except registration and login require valid JWT token
2. **Authorization**: Role-based access control implemented
3. **Input Validation**: All inputs are validated and sanitized
4. **File Upload**: File types and sizes are restricted
5. **Rate Limiting**: API calls are rate-limited to prevent abuse
6. **HTTPS**: Use HTTPS in production
7. **CORS**: Configure CORS properly for web applications

## Support

For API support and questions:
- Email: api-support@baimir.com
- Documentation: https://docs.baimir.com
- Status Page: https://status.baimir.com

---

**Version**: 1.0.0
**Last Updated**: January 15, 2025
**Base URL**: `http://localhost:8080/api/v1` (Development)
**Production URL**: `https://api.baimir.com/v1`
