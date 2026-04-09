# Baimir Platform API Documentation Index

## Overview

This directory contains comprehensive API documentation for the Baimir platform, organized by functional groups. Each document provides detailed endpoint specifications, request/response formats, error codes, and usage guidelines.

## API Documentation Structure

### 🔐 Authentication & Security
- **[Authentication API](API_AUTHENTICATION.md)** - User registration, login, token management, and logout
  - User registration and account creation
  - JWT-based authentication system
  - Token refresh and session management
  - Secure logout functionality

### 👥 User Management
- **[Users API](API_USERS.md)** - User account management and profile operations
  - User CRUD operations
  - Profile management
  - Role-based access control
  - User statistics and analytics

### 🏭 Machine Management
- **[Machines API](API_MACHINES.md)** - Industrial machine registration and management
  - Machine registration and specifications
  - Search and filtering capabilities
  - Archive/unarchive functionality
  - Machine statistics and reporting

### 📋 Request Management
- **[Requests API](API_REQUESTS.md)** - Repair request lifecycle management
  - Request creation and updates
  - Status tracking and workflow
  - Priority and urgency management
  - Request analytics and statistics

### 💼 Offer Management
- **[Offers API](API_OFFERS.md)** - Engineer proposals and pricing management
  - Offer creation and submission
  - Acceptance and rejection workflow
  - Pricing and timeline management
  - Offer statistics and analytics

### 💬 Communication System
- **[Messages API](API_MESSAGES.md)** - Real-time messaging between users
  - Message sending and receiving
  - Read status tracking
  - Conversation management
  - Message history and search

### 🔧 Repair Documentation
- **[Repair History API](API_REPAIR_HISTORY.md)** - Completed repair records and documentation
  - Work documentation and reporting
  - Parts and labor cost tracking
  - Maintenance recommendations
  - Repair analytics and trends

### 📁 File Management
- **[Files API](API_FILES.md)** - Secure file upload, storage, and management
  - Multi-format file upload support
  - S3-compatible storage integration
  - File access control and permissions
  - File metadata and organization

### 🔔 Notification System
- **[Notifications API](API_NOTIFICATIONS.md)** - Real-time notifications and alerts
  - Event-driven notifications
  - Read status and management
  - Bulk notification capabilities
  - Notification preferences and settings

### 📊 Reporting & Analytics
- **[Reports API](API_REPORTS.md)** - Comprehensive reporting and business intelligence
  - Financial summaries and analysis
  - Performance metrics and KPIs
  - Custom report generation
  - Multiple export formats

## Quick Reference

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication
All endpoints (except registration and login) require JWT authentication:
```
Authorization: Bearer <access_token>
```

### Common Response Format
```json
{
  "success": true|false,
  "message": "Human readable message",
  "data": { ... },
  "error": "Error description (if success=false)",
  "pagination": { ... } // For paginated responses
}
```

### HTTP Status Codes
- `200` - Success
- `201` - Created
- `400` - Bad Request / Validation Error
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `413` - Payload Too Large
- `429` - Too Many Requests
- `500` - Internal Server Error

## API Endpoint Summary

| Group | Endpoints | Description |
|-------|-----------|-------------|
| **Authentication** | 4 endpoints | User registration, login, token refresh, logout |
| **Users** | 8 endpoints | User management, profiles, role updates |
| **Machines** | 7 endpoints | Machine CRUD, search, statistics |
| **Requests** | 7 endpoints | Repair request management, status updates |
| **Offers** | 9 endpoints | Engineer proposals, acceptance workflow |
| **Messages** | 9 endpoints | Real-time communication, conversations |
| **Repair History** | 6 endpoints | Work documentation, cost tracking |
| **Files** | 8 endpoints | File upload, download, management |
| **Notifications** | 8 endpoints | Real-time alerts, bulk notifications |
| **Reports** | 7 endpoints | Business intelligence, analytics |

**Total: 73+ API endpoints**

## User Roles and Permissions

### Customer
- Create and manage repair requests
- Register and manage machines
- Communicate with engineers
- Accept/reject offers
- View repair history for their machines
- Generate reports for their data

### Engineer
- View and respond to repair requests
- Create and manage offers
- Communicate with customers
- Document completed repairs
- Generate performance reports
- Upload work-related files

### Admin
- Full system access
- User management and role assignment
- System-wide analytics and reporting
- Bulk operations and notifications
- Content moderation and oversight

## Rate Limiting

- **Authentication endpoints**: 5 requests per minute
- **File upload endpoints**: 10 requests per minute
- **General API endpoints**: 100 requests per minute
- **Bulk operations**: 5 requests per minute

## Data Formats

### Date/Time
All timestamps use ISO 8601 format: `2025-01-15T10:00:00Z`

### Currency
Default currency is KZT (Kazakhstani Tenge). Amounts are stored as decimal numbers.

### File Sizes
File sizes are in bytes. Maximum upload size is 100MB per file.

### Pagination
```json
{
  "page": 1,
  "limit": 10,
  "total": 25,
  "total_pages": 3,
  "has_next": true,
  "has_prev": false
}
```

## Error Handling

### Validation Errors
```json
{
  "success": false,
  "error": "Validation failed",
  "details": "Field 'email' is required"
}
```

### Authentication Errors
```json
{
  "success": false,
  "error": "Authentication required",
  "code": "UNAUTHORIZED"
}
```

### Business Logic Errors
```json
{
  "success": false,
  "error": "Cannot delete machine with active requests",
  "code": "HAS_ACTIVE_REQUESTS"
}
```

## Integration Examples

For practical integration examples in multiple programming languages, see:
- **[API Examples](../API_EXAMPLES.md)** - Code samples in JavaScript, Python, Go, PHP, Java, and C#

## Support and Resources

- **GitHub Repository**: [Baimir Platform](https://github.com/baimir/platform)
- **API Support**: api-support@baimir.com
- **Documentation Updates**: docs@baimir.com
- **Community Discord**: [Join our community](https://discord.gg/baimir)

## Version Information

- **API Version**: v1
- **Documentation Version**: 1.0.0
- **Last Updated**: January 15, 2025
- **Platform Version**: 1.0.0

---

**Note**: This documentation reflects the current state of the Baimir platform API. For the most up-to-date information, please refer to the individual API documentation files and the platform's changelog.
