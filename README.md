# Baimir Platform

**Baimir** is a comprehensive platform that connects factory owners with qualified engineers for machine repair services. The platform provides a complete workflow from repair request creation to completion, including communication, file management, notifications, and reporting.

## 🚀 Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- PostgreSQL 15+
- MongoDB 6+
- Minio (S3-compatible storage)

### Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd baimir
```

2. **Start infrastructure services**
```bash
docker-compose up -d postgres mongodb minio
```

3. **Run database migrations**
```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" up
```

4. **Build and run the server**
```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

The API will be available at `http://localhost:8080/api/v1`

### Environment Configuration

Create a `.env` file:
```env
# Database
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=baimir

MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=baimir_logs

# Minio S3
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=baimir-files

# JWT
JWT_SECRET=your-super-secret-jwt-key
JWT_ACCESS_EXPIRY=1h
JWT_REFRESH_EXPIRY=24h

# Server
SERVER_PORT=8080
SERVER_HOST=localhost
```

## 📚 Documentation

- **[API Documentation](API_DOCUMENTATION.md)** - Complete API reference
- **[Code Examples](API_EXAMPLES.md)** - Integration examples in multiple languages

## 🏗️ Architecture

### Clean Architecture Structure
```
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── migrate/           # Database migration tool
├── internal/              # Private application code
│   ├── entities/          # Business entities
│   ├── usecases/          # Business logic
│   ├── repositories/      # Data access layer
│   ├── handlers/          # HTTP handlers
│   └── middleware/        # HTTP middleware
├── migrations/            # Database migrations
├── configs/              # Configuration files
└── docs/                 # Documentation
```

### Technology Stack

- **Backend**: Go 1.21, Gin Web Framework
- **Database**: PostgreSQL 15 (main data), MongoDB 6 (logs)
- **Storage**: Minio S3-compatible object storage
- **Authentication**: JWT with access/refresh tokens
- **Validation**: go-playground/validator
- **Migration**: golang-migrate
- **Logging**: structured logging with slog

## 🎯 Features

### Core Modules

1. **👥 User Management** - Registration, authentication, profile management
2. **🏭 Machine Management** - Machine registration, specifications, location tracking
3. **📋 Request Management** - Repair request creation with priorities and urgency levels
4. **💼 Offer Management** - Engineer proposals with pricing and timelines
5. **💬 Communication System** - Real-time messaging between customers and engineers
6. **🔧 Repair History** - Complete repair documentation
7. **📁 File Management** - Secure file upload/download with S3 storage
8. **🔔 Notification System** - Real-time notifications for important events
9. **📊 Reporting System** - Comprehensive reporting with multiple formats

### API Endpoints

- **Authentication**: `/auth/*` - Registration, login, token management
- **Users**: `/users/*` - User CRUD operations
- **Machines**: `/machines/*` - Machine management
- **Requests**: `/requests/*` - Repair request management
- **Offers**: `/offers/*` - Engineer offer management
- **Messages**: `/messages/*` - Communication system
- **Repair History**: `/repair-histories/*` - Repair documentation
- **Files**: `/files/*` - File upload/download
- **Notifications**: `/notifications/*` - Notification management
- **Reports**: `/reports/*` - Report generation

## 🔧 Development

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Database Operations
```bash
# Create new migration
migrate create -ext sql -dir migrations -seq migration_name

# Run migrations
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" up

# Rollback migrations
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" down
```

## 🚀 Deployment

### Docker Deployment
```bash
# Build Docker image
docker build -t baimir-api .

# Run with Docker Compose
docker-compose up -d
```

## 🔒 Security

- JWT-based authentication with access/refresh tokens
- Role-based access control (customer, engineer, admin)
- Input validation and sanitization
- File upload security with type validation
- Rate limiting and CORS protection

## 📈 Integration Testing Results

✅ **All modules tested and working:**
- 🔐 Authentication & Authorization - PASSED
- 👥 User Management - PASSED
- 🏭 Machine Management - PASSED
- 📋 Request Management - PASSED
- 💼 Offer Management - PASSED
- 💬 Message System - PASSED
- 🔧 Repair History - PASSED
- 📁 File Management - PASSED
- 🔔 Notifications - PASSED
- 📊 Reporting System - PASSED

**Complete workflow tested:** Customer → Machine → Request → Engineer → Offer → Message → Repair → File → Notification → Report

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 📞 Support

- **Documentation**: [API Docs](API_DOCUMENTATION.md)
- **Examples**: [Code Examples](API_EXAMPLES.md)
- **Issues**: GitHub Issues

---

**🚀 Baimir Platform is ready for production!**

*Made with ❤️ for the industrial maintenance community*
