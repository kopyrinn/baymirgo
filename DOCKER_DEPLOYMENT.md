# Docker Deployment Guide

This guide explains how to deploy the Baimir platform using Docker and Docker Compose.

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- Make (optional, for convenience commands)

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd baimir
cp .env.example .env
```

### 2. Configure Environment

Edit `.env` file with your configuration:

```bash
# Update these values for production
JWT_SECRET=your-super-secret-jwt-key-change-in-production
POSTGRES_PASSWORD=your-secure-password
MONGO_PASSWORD=your-secure-mongo-password
MINIO_SECRET_KEY=your-secure-minio-key
```

### 3. Start Services

**Development Mode (with hot reload):**
```bash
make docker-dev
# or
docker-compose -f docker-compose.dev.yml up -d
```

**Production Mode:**
```bash
make docker-up
# or
docker-compose up -d
```

### 4. Run Migrations

```bash
# Development
make migrate-dev

# Production
make migrate
```

### 5. Health Check

```bash
./scripts/health-check.sh
# or
make health
```

## Docker Compose Files

### docker-compose.yml (Production)
- Optimized for production deployment
- Uses built Docker image
- Includes resource limits
- Proper health checks and restart policies

### docker-compose.dev.yml (Development)
- Hot reload with Air
- Debug port exposed (2345)
- Volume mounts for live code changes
- Debug logging enabled

### docker-compose.prod.yml (Production with Nginx)
- Includes Nginx reverse proxy
- SSL/TLS termination
- Load balancing ready
- Production security settings

## Services

### Application (app)
- **Port**: 8080
- **Health Check**: `/health`
- **Dependencies**: PostgreSQL, MongoDB, Minio, Redis

### PostgreSQL (postgres)
- **Port**: 5432
- **Database**: baimir
- **Volume**: Persistent data storage

### MongoDB (mongodb)
- **Port**: 27017
- **Database**: baimir_logs
- **Usage**: Application logging and audit trails

### Minio (minio)
- **Port**: 9000 (API), 9001 (Console)
- **Usage**: File storage (S3-compatible)
- **Console**: http://localhost:9001

### Redis (redis)
- **Port**: 6379
- **Usage**: Caching and session storage

## Available Commands

### Make Commands

```bash
# Development
make docker-dev          # Start development environment
make docker-dev-stop     # Stop development environment
make docker-dev-logs     # View development logs
make docker-dev-clean    # Clean development containers

# Production
make docker-build        # Build application image
make docker-up           # Start production environment
make docker-down         # Stop production environment
make docker-logs         # View production logs
make docker-clean        # Clean production containers

# Database
make migrate-dev         # Run migrations (development)
make migrate             # Run migrations (production)
make db-shell            # Connect to PostgreSQL
make mongo-shell         # Connect to MongoDB

# Utilities
make health              # Check application health
make status              # Show container status
make docker-shell        # Open shell in app container
```

### Direct Docker Commands

```bash
# Start services
docker-compose up -d

# View logs
docker-compose logs -f app

# Execute commands in container
docker-compose exec app sh

# Stop services
docker-compose down

# Clean up
docker-compose down -v --remove-orphans
```

## Environment Variables

### Required Variables

```bash
# Database
POSTGRES_PASSWORD=secure-password
MONGO_PASSWORD=secure-password

# JWT
JWT_SECRET=minimum-32-character-secret-key

# Minio
MINIO_SECRET_KEY=secure-minio-key
```

### Optional Variables

```bash
# Ports
APP_PORT=8080
POSTGRES_PORT=5432
MONGO_PORT=27017
MINIO_PORT=9000
REDIS_PORT=6379

# Application
GIN_MODE=release
LOG_LEVEL=info
CORS_ALLOWED_ORIGINS=*
```

## Production Deployment

### 1. Security Configuration

```bash
# Generate secure secrets
JWT_SECRET=$(openssl rand -base64 32)
POSTGRES_PASSWORD=$(openssl rand -base64 16)
MONGO_PASSWORD=$(openssl rand -base64 16)
MINIO_SECRET_KEY=$(openssl rand -base64 16)
```

### 2. SSL/TLS Setup

Create SSL certificates and update nginx configuration:

```bash
mkdir -p nginx/ssl
# Copy your SSL certificates to nginx/ssl/
```

### 3. Resource Limits

The production compose file includes resource limits:

```yaml
deploy:
  resources:
    limits:
      memory: 512M
      cpus: '0.5'
    reservations:
      memory: 256M
      cpus: '0.25'
```

### 4. Monitoring

Set up monitoring and logging:

```bash
# View application metrics
curl http://localhost:8080/metrics

# Monitor container resources
docker stats

# View logs
docker-compose logs -f --tail=100
```

## Troubleshooting

### Common Issues

1. **Port conflicts**
   ```bash
   # Check what's using the port
   lsof -i :8080
   
   # Change port in .env
   APP_PORT=8081
   ```

2. **Database connection issues**
   ```bash
   # Check database status
   docker-compose exec postgres pg_isready -U postgres
   
   # View database logs
   docker-compose logs postgres
   ```

3. **Application won't start**
   ```bash
   # Check application logs
   docker-compose logs app
   
   # Check dependencies
   ./scripts/health-check.sh
   ```

4. **File upload issues**
   ```bash
   # Check Minio status
   curl http://localhost:9000/minio/health/live
   
   # Check Minio logs
   docker-compose logs minio
   ```

### Health Checks

```bash
# Application health
curl http://localhost:8080/health

# Database health
docker-compose exec postgres pg_isready -U postgres

# Minio health
curl http://localhost:9000/minio/health/live

# Redis health
docker-compose exec redis redis-cli ping
```

### Backup and Restore

```bash
# Backup database
docker-compose exec postgres pg_dump -U postgres baimir > backup.sql

# Restore database
docker-compose exec -T postgres psql -U postgres baimir < backup.sql

# Backup Minio data
docker-compose exec minio mc mirror /data /backup

# Backup volumes
docker run --rm -v baimir_postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres_backup.tar.gz -C /data .
```

## Performance Tuning

### Database Optimization

```bash
# PostgreSQL configuration
# Add to docker-compose.yml postgres service:
command: postgres -c shared_preload_libraries=pg_stat_statements -c pg_stat_statements.track=all
```

### Application Optimization

```bash
# Enable production optimizations
GIN_MODE=release
LOG_LEVEL=warn
RATE_LIMIT_ENABLED=true
```

### Resource Monitoring

```bash
# Monitor resource usage
docker stats

# Check disk usage
docker system df

# Clean up unused resources
docker system prune -f
```

## Scaling

### Horizontal Scaling

```bash
# Scale application instances
docker-compose up -d --scale app=3

# Use load balancer (nginx)
docker-compose -f docker-compose.prod.yml up -d
```

### Database Scaling

For production, consider:
- PostgreSQL read replicas
- MongoDB replica sets
- Redis clustering
- Minio distributed mode

## Support

- **Documentation**: See `docs/` directory
- **Issues**: GitHub Issues
- **Health Check**: `./scripts/health-check.sh`
- **Logs**: `docker-compose logs -f`
