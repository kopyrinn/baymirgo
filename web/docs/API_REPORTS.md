# Reports API Documentation

Base URL: `http://localhost:8080/api/v1`

## Overview

The Reports API provides comprehensive reporting and analytics capabilities for the Baimir platform. It generates various types of reports including financial summaries, performance metrics, and operational statistics.

## Endpoints

### Get All Reports

**GET** `/reports`

Retrieves a paginated list of generated reports.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `page` (integer, optional): Page number (default: 1)
- `limit` (integer, optional): Items per page (default: 10, max: 100)
- `type` (string, optional): Filter by report type
- `status` (string, optional): Filter by status (pending, completed, failed)
- `created_by` (integer, optional): Filter by creator (admin only)
- `date_from` (string, optional): Filter from date (ISO 8601)
- `date_to` (string, optional): Filter to date (ISO 8601)

**Response 200 - Success:**
```json
{
  "success": true,
  "reports": [
    {
      "id": 1,
      "type": "financial_summary",
      "title": "Monthly Financial Summary - January 2025",
      "description": "Complete financial overview including revenue, costs, and profit margins",
      "status": "completed",
      "file_path": "reports/2025/01/financial_summary_202501.pdf",
      "file_size": 1048576,
      "parameters": "{\"month\": \"2025-01\", \"include_charts\": true}",
      "created_by": 1,
      "created_at": "2025-01-15T10:00:00Z",
      "completed_at": "2025-01-15T10:05:00Z",
      "updated_at": "2025-01-15T10:05:00Z"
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

### Get Report by ID

**GET** `/reports/{id}`

Retrieves a specific report by its ID.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Report ID

**Response 200 - Success:**
```json
{
  "success": true,
  "report": {
    "id": 1,
    "type": "financial_summary",
    "title": "Monthly Financial Summary - January 2025",
    "description": "Complete financial overview including revenue, costs, and profit margins for January 2025",
    "status": "completed",
    "file_path": "reports/2025/01/financial_summary_202501.pdf",
    "file_size": 1048576,
    "parameters": "{\"month\": \"2025-01\", \"include_charts\": true, \"currency\": \"KZT\"}",
    "created_by": 1,
    "created_at": "2025-01-15T10:00:00Z",
    "completed_at": "2025-01-15T10:05:00Z",
    "updated_at": "2025-01-15T10:05:00Z"
  }
}
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Report not found"
}
```

### Generate Report

**POST** `/reports`

Generates a new report based on specified parameters.

**Request Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "type": "string (required, enum: financial_summary|performance_metrics|user_activity|machine_utilization|repair_analytics|custom)",
  "title": "string (required)",
  "description": "string (optional)",
  "parameters": "object (required)",
  "format": "string (optional, enum: pdf|csv|xlsx|json, default: pdf)"
}
```

**Response 201 - Success:**
```json
{
  "success": true,
  "message": "Report generation started",
  "report": {
    "id": 2,
    "type": "performance_metrics",
    "title": "Q4 2024 Performance Report",
    "description": "Quarterly performance analysis with KPIs and trends",
    "status": "pending",
    "file_path": null,
    "file_size": null,
    "parameters": "{\"quarter\": \"Q4-2024\", \"include_trends\": true}",
    "created_by": 1,
    "created_at": "2025-01-15T11:00:00Z",
    "completed_at": null,
    "updated_at": "2025-01-15T11:00:00Z"
  }
}
```

**Response 400 - Validation Error:**
```json
{
  "success": false,
  "error": "validation error: invalid report type"
}
```

### Download Report

**GET** `/reports/{id}/download`

Downloads the generated report file.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Report ID

**Response 200 - Success:**
```
Content-Type: application/pdf (or appropriate MIME type)
Content-Disposition: attachment; filename="financial_summary_202501.pdf"
Content-Length: 1048576

[Binary file content]
```

**Response 404 - Not Found:**
```json
{
  "success": false,
  "error": "Report not found or not yet completed"
}
```

**Response 403 - Access Denied:**
```json
{
  "success": false,
  "error": "You don't have permission to download this report"
}
```

### Delete Report

**DELETE** `/reports/{id}`

Soft deletes a report. Only the creator or admin can delete.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Report ID

**Response 200 - Success:**
```json
{
  "success": true,
  "message": "Report deleted successfully"
}
```

### Get Report Status

**GET** `/reports/{id}/status`

Checks the generation status of a report.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Path Parameters:**
- `id` (integer, required): Report ID

**Response 200 - Success:**
```json
{
  "success": true,
  "status": "completed",
  "progress": 100,
  "message": "Report generation completed successfully",
  "estimated_completion": null,
  "file_ready": true
}
```

**Response 200 - In Progress:**
```json
{
  "success": true,
  "status": "pending",
  "progress": 45,
  "message": "Generating charts and graphs",
  "estimated_completion": "2025-01-15T11:05:00Z",
  "file_ready": false
}
```

### Get Available Report Types

**GET** `/reports/types`

Retrieves available report types and their parameters.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "report_types": [
    {
      "type": "financial_summary",
      "name": "Financial Summary",
      "description": "Revenue, costs, and profit analysis",
      "parameters": [
        {
          "name": "period",
          "type": "string",
          "required": true,
          "description": "Reporting period (YYYY-MM or YYYY-QN)"
        },
        {
          "name": "include_charts",
          "type": "boolean",
          "required": false,
          "default": true,
          "description": "Include visual charts and graphs"
        }
      ],
      "formats": ["pdf", "xlsx", "csv"]
    },
    {
      "type": "performance_metrics",
      "name": "Performance Metrics",
      "description": "KPIs and performance indicators",
      "parameters": [
        {
          "name": "date_from",
          "type": "date",
          "required": true,
          "description": "Start date for analysis"
        },
        {
          "name": "date_to",
          "type": "date",
          "required": true,
          "description": "End date for analysis"
        }
      ],
      "formats": ["pdf", "xlsx"]
    }
  ]
}
```

### Get Report Templates

**GET** `/reports/templates`

Retrieves predefined report templates.

**Request Headers:**
```
Authorization: Bearer <access_token>
```

**Response 200 - Success:**
```json
{
  "success": true,
  "templates": [
    {
      "id": 1,
      "name": "Monthly Business Review",
      "type": "financial_summary",
      "description": "Standard monthly business performance report",
      "default_parameters": {
        "include_charts": true,
        "include_trends": true,
        "currency": "KZT"
      }
    },
    {
      "id": 2,
      "name": "Engineer Performance Report",
      "type": "performance_metrics",
      "description": "Individual engineer performance analysis",
      "default_parameters": {
        "include_ratings": true,
        "include_revenue": true
      }
    }
  ]
}
```

## Report Types

### Financial Summary
- Revenue analysis by period
- Cost breakdown (parts, labor, overhead)
- Profit margins and trends
- Payment status and outstanding amounts
- Top performing engineers and customers

### Performance Metrics
- Request completion rates
- Average response times
- Customer satisfaction scores
- Engineer efficiency metrics
- System utilization statistics

### User Activity
- User registration trends
- Login frequency and patterns
- Feature usage statistics
- Geographic distribution
- Role-based activity analysis

### Machine Utilization
- Machine downtime analysis
- Repair frequency by machine type
- Maintenance cost trends
- Age vs. repair correlation
- Manufacturer performance comparison

### Repair Analytics
- Common repair types and frequency
- Seasonal repair patterns
- Cost analysis by repair category
- Parts usage statistics
- Warranty claim analysis

## Report Formats

- **PDF**: Professional formatted reports with charts and graphs
- **CSV**: Raw data export for further analysis
- **XLSX**: Excel format with multiple sheets and formatting
- **JSON**: Structured data for API integration

## Report Status

- `pending` - Report generation queued or in progress
- `completed` - Report successfully generated and ready for download
- `failed` - Report generation failed due to error
- `cancelled` - Report generation was cancelled

## Error Codes

- `REPORT_NOT_FOUND` - Report with specified ID not found
- `ACCESS_DENIED` - Insufficient permissions to access report
- `VALIDATION_ERROR` - Report parameters validation failed
- `GENERATION_FAILED` - Report generation process failed
- `INVALID_PARAMETERS` - Report parameters are invalid
- `TEMPLATE_NOT_FOUND` - Report template not found

## Permissions

- **Customers**: Can generate reports for their own data (requests, machines, payments)
- **Engineers**: Can generate reports for their work (completed repairs, earnings, performance)
- **Admins**: Can generate all types of reports and access system-wide analytics

## Scheduling

- Reports can be scheduled for automatic generation
- Recurring reports (daily, weekly, monthly, quarterly)
- Email delivery of completed reports
- Retention policies for old reports

## Data Privacy

- Reports respect user privacy and data access permissions
- Personal information is anonymized in aggregate reports
- Audit trail for all report generation and access
- Compliance with data protection regulations
