# Complete Work API Documentation

## Overview

The Complete Work API allows engineers to complete work on active repair requests and automatically create repair history records. This endpoint implements the new workflow where repair history is created **after** work completion rather than before.

## Endpoint

**POST** `/api/v1/requests/{request_id}/complete-work`

Complete work on an active repair request and create repair history.

## Authentication

Requires JWT authentication with `engineer` role.

## Request Parameters

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| request_id | integer | Yes | ID of the request to complete |

### Request Body

```json
{
  "issues": "string (required, min 10 chars, max 2000 chars)",
  "resolution": "string (required, min 10 chars, max 2000 chars)", 
  "work_performed": "string (required, min 10 chars, max 2000 chars)",
  "parts_used": ["string", "string", ...] (optional),
  "actual_duration": "integer (required, min 1 hour)",
  "cost": "number (required, min 0)",
  "attachments": ["string", "string", ...] (optional),
  "quality_rating": "integer (optional, 1-5)",
  "customer_feedback": "string (optional)"
}
```

### Field Descriptions

- **issues**: Detailed description of problems found during repair
- **resolution**: Detailed description of how problems were resolved
- **work_performed**: Step-by-step description of work performed
- **parts_used**: Array of parts/components used in repair
- **actual_duration**: Actual time spent on repair (in hours)
- **cost**: Total cost of repair work
- **attachments**: Array of file paths for photos/documents
- **quality_rating**: Engineer's self-assessment (1-5 stars)
- **customer_feedback**: Any feedback from customer

## Business Logic

### Prerequisites

1. Request must be in `active` status
2. Engineer must have an `accepted` offer for this request
3. Only engineers can complete work

### Process Flow

1. **Validation**: Validates request data and business rules
2. **Authorization**: Verifies engineer has accepted offer for request
3. **Create Repair History**: Creates completed repair history record
4. **Update Request**: Changes request status to `completed`
5. **Response**: Returns created repair history

## Response

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Work completed successfully",
  "repair_history": {
    "id": 1,
    "request_id": 32,
    "machine_id": 20,
    "engineer_id": 19,
    "customer_id": 18,
    "offer_id": 26,
    "title": "Ремонт стиральной машины",
    "description": "Не работает отжим, нужна диагностика",
    "status": "completed",
    "priority": "medium",
    "start_date": "2025-09-26T05:05:15Z",
    "end_date": "2025-09-26T08:05:15Z",
    "estimated_duration": 3,
    "actual_duration": 3,
    "cost": 15000,
    "parts_used": [
      "Подшипник SKF 6205",
      "Приводной ремень Gates 1194 J5"
    ],
    "work_performed": "1. Разборка стиральной машины\n2. Диагностика неисправностей\n3. Замена подшипника барабана",
    "issues": "Обнаружена поломка подшипника барабана и износ приводного ремня",
    "resolution": "Заменил подшипник барабана SKF 6205, установил новый приводной ремень",
    "quality_rating": 5,
    "customer_feedback": "Отличная работа!",
    "attachments": ["repair_before.jpg", "repair_after.jpg"],
    "created_at": "2025-09-26T08:05:15Z",
    "updated_at": "2025-09-26T08:05:15Z"
  }
}
```

### Error Responses

#### 400 Bad Request - Validation Error
```json
{
  "success": false,
  "error": "Failed to complete work: validation error: issues description must be at least 10 characters"
}
```

#### 403 Forbidden - Role Check
```json
{
  "success": false,
  "error": "Only engineers can complete work"
}
```

#### 403 Forbidden - No Accepted Offer
```json
{
  "success": false,
  "error": "Failed to complete work: engineer does not have an accepted offer for this request"
}
```

#### 400 Bad Request - Wrong Status
```json
{
  "success": false,
  "error": "Failed to complete work: request must be in active status to complete work, current status: pending"
}
```

#### 404 Not Found - Request Not Found
```json
{
  "success": false,
  "error": "Failed to complete work: failed to get request: request with ID 999 not found"
}
```

## Example Usage

### Complete Work with Full Details

```bash
curl -X POST \
  -H "Authorization: Bearer <engineer_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "issues": "Обнаружена поломка подшипника барабана и износ приводного ремня. Также была засорена сливная система.",
    "resolution": "Заменил подшипник барабана SKF 6205, установил новый приводной ремень Gates 1194 J5, прочистил сливную систему и фильтр.",
    "work_performed": "1. Разборка стиральной машины\n2. Диагностика неисправностей\n3. Замена подшипника барабана\n4. Установка нового приводного ремня\n5. Очистка сливной системы\n6. Сборка и тестирование",
    "parts_used": ["Подшипник SKF 6205", "Приводной ремень Gates 1194 J5", "Фильтр сливной системы"],
    "actual_duration": 3,
    "cost": 15000,
    "attachments": ["repair_before.jpg", "repair_after.jpg"],
    "quality_rating": 5,
    "customer_feedback": "Отличная работа! Машина работает как новая. Спасибо за профессионализм!"
  }' \
  "http://localhost:8080/api/v1/requests/32/complete-work"
```

### Minimal Complete Work Request

```bash
curl -X POST \
  -H "Authorization: Bearer <engineer_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "issues": "Неисправность в электрической системе",
    "resolution": "Заменил поврежденные провода и контакты",
    "work_performed": "Диагностика, замена проводов, тестирование системы",
    "actual_duration": 2,
    "cost": 5000
  }' \
  "http://localhost:8080/api/v1/requests/32/complete-work"
```

## New Workflow Benefits

### Old Workflow:
1. Request (pending) → Offer → Accept → Request (active)
2. **Create RepairHistory** (in_progress)
3. **Complete RepairHistory** → Request (completed)

### New Workflow:
1. Request (pending) → Offer → Accept → Request (active)
2. **[Engineer performs work]**
3. **Complete Work** → Request (completed) + RepairHistory (completed)

### Advantages:
- ✅ **More logical**: Repair history created after actual work
- ✅ **Accurate data**: Engineer knows exactly what was done
- ✅ **Simplified process**: One API call instead of two
- ✅ **Better UX**: Engineer provides real feedback, not estimates
- ✅ **Complete information**: All repair details captured at once
