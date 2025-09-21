# Offers API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Offers API manages proposals submitted by engineers in response to repair requests. Engineers can create offers with pricing and timelines, while customers can accept or reject them.

## Endpoints

### Get All Offers

**GET** `/offers`

Retrieves a paginated list of offers with filtering capabilities.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `status` (string, optional): Filter by status (pending, accepted, rejected, withdrawn)
- `engineer_id` (integer, optional): Filter by engineer
- `request_id` (integer, optional): Filter by request
- `customer_id` (integer, optional): Filter by customer (admin only)
- `price_min` (number, optional): Minimum price filter
- `price_max` (number, optional): Maximum price filter
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)

**Response 200 - Success:**
```json
{
  "success": true,
  "offers": [
    {
      "id": 1,
      "request_id": 1,
      "engineer_id": 2,
      "price": 15000.00,
      "currency": "KZT",
      "estimated_duration": "2 days",
      "description": "Complete spindle bearing replacement including parts and labor",
      "proposed_date": "2025-01-18T09:00:00Z",
      "status": "pending",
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

### Get Offer by ID

**GET** `/offers/{id}`

Retrieves a specific offer by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Response 200 - Success:**
```json
{
  "success": true,
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 2,
    "price": 15000.00,
    "currency": "KZT",
    "estimated_duration": "2 days",
    "description": "Complete spindle bearing replacement. Includes new bearings, seals, and calibration. All parts covered by 6-month warranty.",
    "proposed_date": "2025-01-18T09:00:00Z",
    "status": "pending",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T14:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Offer not found"
}
```

### Create Offer

**POST** `/offers`

Creates a new offer for a repair request. Only engineers can create offers.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "request_id": "integer (required)",
  "price": "number (required, positive)",
  "currency": "string (optional, default: KZT)",
  "estimated_duration": "string (required)",
  "description": "string (required)",
  "proposed_date": "string (optional, ISO 8601 datetime)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Offer created successfully",
  "offer": {
    "id": 2,
    "request_id": 1,
    "engineer_id": 2,
    "price": 12000.00,
    "currency": "KZT",
    "estimated_duration": "1.5 days",
    "description": "Quick spindle repair with temporary fix solution",
    "proposed_date": "2025-01-17T10:00:00Z",
    "status": "pending",
    "created_at": "2025-01-15T15:00:00Z",
    "updated_at": "2025-01-15T15:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: price must be positive"
}
```

**Response 403 - Request Not Available:**
```json
{
  "success": false,
  "error": "Cannot create offer for this request"
}
```

**Response 409 - Duplicate Offer:**
```json
{
  "success": false,
  "error": "You already have an offer for this request"
}
```

### Update Offer

**PUT** `/offers/{id}`

Updates an existing offer. Only the engineer who created it can update, and only if status is pending.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Request Body:**
```json
{
  "price": "number (optional, positive)",
  "currency": "string (optional)",
  "estimated_duration": "string (optional)",
  "description": "string (optional)",
  "proposed_date": "string (optional, ISO 8601 datetime)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Offer updated successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 2,
    "price": 14000.00,
    "currency": "KZT",
    "estimated_duration": "1.8 days",
    "description": "Updated offer with optimized repair process and better pricing",
    "proposed_date": "2025-01-17T14:00:00Z",
    "status": "pending",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T16:00:00Z"
  }
}
```

**Response 400 - Cannot Update:**
```json
{
  "success": false,
  "error": "Cannot update offer with status: accepted"
}
```

### Accept Offer

**PUT** `/offers/{id}/accept`

Accepts an offer. Only the customer who created the request can accept offers.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Offer accepted successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 2,
    "price": 15000.00,
    "currency": "KZT",
    "estimated_duration": "2 days",
    "description": "Complete spindle bearing replacement including parts and labor",
    "proposed_date": "2025-01-18T09:00:00Z",
    "status": "accepted",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T17:00:00Z"
  }
}
```

**Response 400 - Cannot Accept:**
```json
{
  "success": false,
  "error": "Offer is no longer available for acceptance"
}
```

### Reject Offer

**PUT** `/offers/{id}/reject`

Rejects an offer. Only the customer who created the request can reject offers.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Offer rejected successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 2,
    "price": 15000.00,
    "currency": "KZT",
    "estimated_duration": "2 days",
    "description": "Complete spindle bearing replacement including parts and labor",
    "proposed_date": "2025-01-18T09:00:00Z",
    "status": "rejected",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T17:00:00Z"
  }
}
```

### Withdraw Offer

**PUT** `/offers/{id}/withdraw`

Withdraws an offer. Only the engineer who created it can withdraw, and only if status is pending.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Offer withdrawn successfully",
  "offer": {
    "id": 1,
    "request_id": 1,
    "engineer_id": 2,
    "price": 15000.00,
    "currency": "KZT",
    "estimated_duration": "2 days",
    "description": "Complete spindle bearing replacement including parts and labor",
    "proposed_date": "2025-01-18T09:00:00Z",
    "status": "withdrawn",
    "created_at": "2025-01-15T14:00:00Z",
    "updated_at": "2025-01-15T17:00:00Z"
  }
}
```

### Delete Offer

**DELETE** `/offers/{id}`

Soft deletes an offer. Only the engineer who created it or admin can delete.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Offer ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Offer deleted successfully"
}
```

**Response 400 - Cannot Delete:**
```json
{
  "success": false,
  "error": "Cannot delete accepted offer"
}
```

### Get Offers by Request

**GET** `/requests/{request_id}/offers`

Retrieves all offers for a specific request.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `request_id` (integer, required): Request ID

**Response 200 - Success:**
```json
{
  "success": true,
  "offers": [
    {
      "id": 1,
      "request_id": 1,
      "engineer_id": 2,
      "price": 15000.00,
      "currency": "KZT",
      "estimated_duration": "2 days",
      "description": "Complete spindle bearing replacement",
      "proposed_date": "2025-01-18T09:00:00Z",
      "status": "pending",
      "created_at": "2025-01-15T14:00:00Z",
      "updated_at": "2025-01-15T14:00:00Z"
    }
  ]
}
```

## Offer Status Flow

1. **pending** - Initial status when offer is created
2. **accepted** - Customer has accepted the offer
3. **rejected** - Customer has rejected the offer
4. **withdrawn** - Engineer has withdrawn the offer

## Status Rules

- Only pending offers can be accepted, rejected, or withdrawn
- Once accepted, an offer cannot be changed
- Engineers can only have one offer per request
- Accepting an offer automatically rejects all other offers for that request

## Error Codes

- `OFFER_NOT_FOUND` - Offer with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access offer
- `VALIDATION_ERROR` - Request validation failed
- `DUPLICATE_OFFER` - Engineer already has offer for this request
- `INVALID_STATUS` - Operation not allowed for current offer status
- `REQUEST_NOT_AVAILABLE` - Request is not available for offers

## Permissions

- **Engineers**: Can create, view, update, and withdraw their own offers
- **Customers**: Can view offers for their requests and accept/reject them
- **Admins**: Full access to all offer operations
