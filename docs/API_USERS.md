# Users API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Users API provides endpoints for managing user accounts, profiles, and user-related operations. All endpoints require authentication except where noted.

## Endpoints

### Get All Users

**GET** `/users`

Retrieves a paginated list of users. Admin users can see all users, while regular users see limited information.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `role` (string, optional): Filter by role (customer, engineer, admin)
- `search` (string, optional): Search by name, surname, or email
- `is_active` (boolean, optional): Filter by active status

**Response 200 - Success:**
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
      "created_at": "2025-01-15T10:00:00Z",
      "updated_at": "2025-01-15T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 25,
    "total_pages": 3,
    "has_next": true,
    "has_prev": false
  }
}
```

### Get User by ID

**GET** `/users/{id}`

Retrieves a specific user by their ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): User ID

**Response 200 - Success:**
```json
{
  "success": true,
  "user": {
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
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "User not found"
}
```

### Create User

**POST** `/users`

Creates a new user account. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "string (required, valid email)",
  "password": "string (required, min 8 chars)",
  "name": "string (required)",
  "surname": "string (required)",
  "role": "string (required, enum: customer|engineer|admin)",
  "phone": "string (required)",
  "is_active": "boolean (optional, default: true)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "User created successfully",
  "user": {
    "id": 2,
    "email": "newuser@example.com",
    "name": "Jane",
    "surname": "Smith",
    "role": "engineer",
    "phone": "+7-777-123-4568",
    "is_active": true,
    "created_at": "2025-01-15T11:00:00Z",
    "updated_at": "2025-01-15T11:00:00Z"
  }
}
```

### Update User

**PUT** `/users/{id}`

Updates an existing user. Users can update their own profile, admins can update any user.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): User ID

**Request Body:**
```json
{
  "name": "string (optional)",
  "surname": "string (optional)",
  "phone": "string (optional)",
  "is_active": "boolean (optional, admin only)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "User updated successfully",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John Updated",
    "surname": "Doe Updated",
    "role": "customer",
    "phone": "+7-777-123-4569",
    "is_active": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

### Delete User

**DELETE** `/users/{id}`

Soft deletes a user account. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): User ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "User deleted successfully"
}
```

**Response 403 - Cannot Delete Self:**
```json
{
  "success": false,
  "error": "Cannot delete your own account"
}
```

### Get User Profile

**GET** `/users/profile`

Retrieves the current authenticated user's profile.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "user": {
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
}
```

### Update User Profile

**PUT** `/users/profile`

Updates the current authenticated user's profile.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "string (optional)",
  "surname": "string (optional)",
  "phone": "string (optional)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Profile updated successfully",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John Updated",
    "surname": "Doe Updated",
    "role": "customer",
    "phone": "+7-777-123-4569",
    "is_active": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

### Update User Role

**PUT** `/users/{id}/role`

Updates a user's role. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (integer, required): User ID

**Request Body:**
```json
{
  "role": "string (required, enum: customer|engineer|admin)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "User role updated successfully",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John",
    "surname": "Doe",
    "role": "engineer",
    "phone": "+7-777-123-4567",
    "is_active": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

## Error Codes

- `USER_NOT_FOUND` - User with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions
- `VALIDATION_ERROR` - Request validation failed
- `EMAIL_EXISTS` - Email already in use
- `CANNOT_DELETE_SELF` - Cannot delete own account

## User Roles

- `customer` - Factory owner who creates repair requests
- `engineer` - Repair specialist who responds to requests
- `admin` - System administrator with full access

## Permissions

- **Customers**: Can view and update own profile
- **Engineers**: Can view and update own profile, view customer profiles
- **Admins**: Full access to all user operations
