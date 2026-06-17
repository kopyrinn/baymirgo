# Notifications API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Notifications API manages real-time notifications for important events in the system. Users receive notifications for activities like new offers, message replies, request updates, and system announcements.

## Endpoints

### Get All Notifications

**GET** `/notifications`

Retrieves a paginated list of notifications for the current user.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `type` (string, optional): Filter by notification type
- `is_read` (boolean, optional): Filter by read status
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)

**Response 200 - Success:**
```json
{
  "success": true,
  "notifications": [
    {
      "id": 1,
      "user_id": 1,
      "type": "new_offer",
      "title": "New Offer Received",
      "message": "Engineer John Smith has submitted an offer for your CNC machine repair request",
      "entity_type": "offer",
      "entity_id": 1,
      "action_url": "/offers/1",
      "action_text": "View Offer",
      "is_read": false,
      "created_at": "2025-01-15T16:00:00Z",
      "updated_at": "2025-01-15T16:00:00Z"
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

### Get Notification by ID

**GET** `/notifications/{id}`

Retrieves a specific notification by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Notification ID

**Response 200 - Success:**
```json
{
  "success": true,
  "notification": {
    "id": 1,
    "user_id": 1,
    "type": "new_offer",
    "title": "New Offer Received",
    "message": "Engineer John Smith has submitted an offer for your CNC machine repair request. The offer includes complete spindle bearing replacement for 15,000 KZT.",
    "entity_type": "offer",
    "entity_id": 1,
    "action_url": "/offers/1",
    "action_text": "View Offer",
    "is_read": false,
    "created_at": "2025-01-15T16:00:00Z",
    "updated_at": "2025-01-15T16:00:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Notification not found"
}
```

### Create Notification

**POST** `/notifications`

Creates a new notification. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "user_id": "integer (required)",
  "type": "string (required)",
  "title": "string (required)",
  "message": "string (required)",
  "entity_type": "string (optional)",
  "entity_id": "integer (optional)",
  "action_url": "string (optional)",
  "action_text": "string (optional)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Notification created successfully",
  "notification": {
    "id": 2,
    "user_id": 1,
    "type": "system_announcement",
    "title": "System Maintenance Scheduled",
    "message": "The system will undergo maintenance on January 20th from 2:00 AM to 4:00 AM",
    "entity_type": null,
    "entity_id": null,
    "action_url": "/maintenance-info",
    "action_text": "Learn More",
    "is_read": false,
    "created_at": "2025-01-15T17:00:00Z",
    "updated_at": "2025-01-15T17:00:00Z"
  }
}
```

### Mark Notification as Read

**PUT** `/notifications/{id}/read`

Marks a notification as read.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Notification ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Notification marked as read",
  "notification": {
    "id": 1,
    "user_id": 1,
    "type": "new_offer",
    "title": "New Offer Received",
    "message": "Engineer John Smith has submitted an offer for your CNC machine repair request",
    "entity_type": "offer",
    "entity_id": 1,
    "action_url": "/offers/1",
    "action_text": "View Offer",
    "is_read": true,
    "created_at": "2025-01-15T16:00:00Z",
    "updated_at": "2025-01-15T18:00:00Z"
  }
}
```

### Mark All Notifications as Read

**PUT** `/notifications/read-all`

Marks all unread notifications for the current user as read.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "All notifications marked as read",
  "marked_count": 5
}
```

### Delete Notification

**DELETE** `/notifications/{id}`

Soft deletes a notification. Users can only delete their own notifications.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Notification ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Notification deleted successfully"
}
```

### Get Unread Notifications Count

**GET** `/notifications/unread-count`

Retrieves the count of unread notifications for the current user.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "unread_count": 3,
  "by_type": {
    "new_offer": 1,
    "new_message": 2
  }
}
```

### Get Notification Statistics

**GET** `/notifications/stats`

Retrieves notification statistics. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "stats": {
    "total_notifications": 1250,
    "unread_notifications": 85,
    "by_type": {
      "new_offer": 450,
      "new_message": 380,
      "offer_accepted": 120,
      "offer_rejected": 80,
      "request_updated": 150,
      "system_announcement": 70
    },
    "by_user_role": {
      "customer": 600,
      "engineer": 550,
      "admin": 100
    },
    "notifications_today": 25,
    "notifications_this_week": 180,
    "average_read_time_minutes": 15.5
  }
}
```

### Send Bulk Notifications

**POST** `/notifications/bulk`

Sends notifications to multiple users. Admin only endpoint.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "user_ids": "array of integers (required)",
  "type": "string (required)",
  "title": "string (required)",
  "message": "string (required)",
  "entity_type": "string (optional)",
  "entity_id": "integer (optional)",
  "action_url": "string (optional)",
  "action_text": "string (optional)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Bulk notifications sent successfully",
  "sent_count": 15,
  "failed_count": 0
}
```

## Notification Types

### System Generated
- `new_offer` - New offer received for a request
- `offer_accepted` - Your offer was accepted
- `offer_rejected` - Your offer was rejected
- `new_message` - New message received
- `request_updated` - Request status changed
- `repair_completed` - Repair work completed
- `payment_due` - Payment reminder
- `maintenance_reminder` - Scheduled maintenance reminder

### Administrative
- `system_announcement` - System-wide announcements
- `account_warning` - Account-related warnings
- `policy_update` - Terms or policy updates
- `feature_announcement` - New feature announcements

## Notification Priority

- `low` - General information, non-urgent
- `medium` - Important updates, moderate urgency
- `high` - Urgent notifications requiring attention
- `critical` - Emergency notifications, immediate action required

## Real-time Delivery

- Notifications support real-time delivery via WebSocket
- Push notifications for mobile applications
- Email notifications for critical events
- SMS notifications for emergency situations (configurable)

## Error Codes

- `NOTIFICATION_NOT_FOUND` - Notification with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access notification
- `VALIDATION_ERROR` - Request validation failed
- `USER_NOT_FOUND` - Target user not found
- `BULK_SEND_FAILED` - Some notifications failed to send

## Notification Settings

Users can configure notification preferences:
- Email notifications on/off
- Push notifications on/off
- Notification types to receive
- Quiet hours configuration
- Frequency settings (immediate, hourly, daily digest)

## Data Retention

- Notifications are kept for 90 days by default
- Read notifications older than 30 days are automatically archived
- Critical notifications are retained for 1 year
- Users can export their notification history

## Permissions

- **Users**: Can view, mark as read, and delete their own notifications
- **Admins**: Can create notifications, send bulk notifications, and view statistics
- **System**: Automatically creates notifications based on events

## Integration Points

Notifications are automatically created for:
- New repair requests (to relevant engineers)
- New offers (to request creators)
- Offer acceptance/rejection (to engineers)
- New messages (to recipients)
- Request status changes (to all participants)
- System maintenance announcements (to all users)
