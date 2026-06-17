# Authentication API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Authentication API provides endpoints for user registration, login, token management, and logout functionality. All authentication endpoints use JWT tokens for secure access.

## Endpoints

### Register User

**POST** `/auth/register`

Creates a new user account in the system.

**Request Headers:**
```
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
  "phone": "string (required)"
}
```

**Response 201 - Success:**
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
    "is_active": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T10:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "Invalid request data",
  "details": "Key: 'RegisterRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag"
}
```

**Response 409 - User Exists:**
```json
{
  "success": false,
  "error": "User with this email already exists"
}
```

### Login

**POST** `/auth/login`

Authenticates a user and returns access and refresh tokens.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "string (required, valid email)",
  "password": "string (required)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Login successful",
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 3600
  },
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

**Response 400 - Invalid Credentials:**
```json
{
  "success": false,
  "error": "Invalid email or password"
}
```

**Response 401 - Account Inactive:**
```json
{
  "success": false,
  "error": "Account is inactive"
}
```

### Refresh Token

**POST** `/auth/refresh`

Refreshes an expired access token using a valid refresh token.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "refresh_token": "string (required)"
}
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 3600
  }
}
```

**Response 401 - Invalid Token:**
```json
{
  "success": false,
  "error": "Invalid or expired refresh token"
}
```

### Logout

**POST** `/auth/logout`

Invalidates the current user's tokens and logs them out.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

**Response 401 - Unauthorized:**
```json
{
  "success": false,
  "error": "Authentication required"
}
```

## Error Codes

- `VALIDATION_ERROR` - Request validation failed
- `USER_EXISTS` - User with email already exists
- `INVALID_CREDENTIALS` - Invalid email or password
- `ACCOUNT_INACTIVE` - User account is deactivated
- `INVALID_TOKEN` - Token is invalid or expired
- `TOKEN_EXPIRED` - Access token has expired

## Security Notes

- Passwords are hashed using bcrypt with salt
- JWT tokens include user ID, email, and role
- Access tokens expire in 1 hour by default
- Refresh tokens expire in 24 hours by default
- All endpoints validate input data
- Rate limiting applies to authentication endpoints

## Token Structure

**Access Token Claims:**
```json
{
  "user_id": 1,
  "email": "user@example.com",
  "role": "customer",
  "token_type": "access",
  "iss": "baimir-api",
  "sub": "user@example.com",
  "exp": 1758426102,
  "nbf": 1758425202,
  "iat": 1758425202
}
```

**Refresh Token Claims:**
```json
{
  "user_id": 1,
  "email": "user@example.com",
  "token_type": "refresh",
  "iss": "baimir-api",
  "sub": "user@example.com",
  "exp": 1758511502,
  "nbf": 1758425202,
  "iat": 1758425202
}
```
