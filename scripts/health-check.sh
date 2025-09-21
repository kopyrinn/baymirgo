#!/bin/bash

# Health check script for Baimir application
# This script checks if all services are running and healthy

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
APP_URL="http://localhost:8080"
POSTGRES_HOST="localhost"
POSTGRES_PORT="5432"
MONGODB_HOST="localhost"
MONGODB_PORT="27017"
MINIO_HOST="localhost"
MINIO_PORT="9000"
REDIS_HOST="localhost"
REDIS_PORT="6379"

echo "🏥 Baimir Application Health Check"
echo "=================================="

# Function to check if a port is open
check_port() {
    local host=$1
    local port=$2
    local service=$3
    
    if nc -z "$host" "$port" 2>/dev/null; then
        echo -e "✅ $service is ${GREEN}UP${NC} ($host:$port)"
        return 0
    else
        echo -e "❌ $service is ${RED}DOWN${NC} ($host:$port)"
        return 1
    fi
}

# Function to check HTTP endpoint
check_http() {
    local url=$1
    local service=$2
    
    if curl -f -s "$url" > /dev/null 2>&1; then
        echo -e "✅ $service is ${GREEN}HEALTHY${NC} ($url)"
        return 0
    else
        echo -e "❌ $service is ${RED}UNHEALTHY${NC} ($url)"
        return 1
    fi
}

# Check infrastructure services
echo "🔧 Infrastructure Services:"
check_port "$POSTGRES_HOST" "$POSTGRES_PORT" "PostgreSQL"
POSTGRES_STATUS=$?

check_port "$MONGODB_HOST" "$MONGODB_PORT" "MongoDB"
MONGODB_STATUS=$?

check_port "$MINIO_HOST" "$MINIO_PORT" "Minio"
MINIO_STATUS=$?

check_port "$REDIS_HOST" "$REDIS_PORT" "Redis"
REDIS_STATUS=$?

echo ""

# Check application
echo "🚀 Application Services:"
check_http "$APP_URL/health" "Baimir API"
APP_STATUS=$?

# Check specific endpoints
if [ $APP_STATUS -eq 0 ]; then
    echo ""
    echo "🔍 API Endpoints:"
    
    # Check auth endpoint
    if curl -f -s "$APP_URL/api/v1/auth/login" -X POST -H "Content-Type: application/json" -d '{}' > /dev/null 2>&1; then
        echo -e "✅ Auth endpoint is ${GREEN}ACCESSIBLE${NC}"
    else
        echo -e "⚠️  Auth endpoint returned ${YELLOW}ERROR${NC} (expected for empty request)"
    fi
    
    # Check users endpoint (should require auth)
    if curl -f -s "$APP_URL/api/v1/users" > /dev/null 2>&1; then
        echo -e "⚠️  Users endpoint is ${YELLOW}ACCESSIBLE WITHOUT AUTH${NC}"
    else
        echo -e "✅ Users endpoint properly ${GREEN}REQUIRES AUTH${NC}"
    fi
fi

echo ""

# Overall status
TOTAL_ERRORS=$((POSTGRES_STATUS + MONGODB_STATUS + MINIO_STATUS + REDIS_STATUS + APP_STATUS))

if [ $TOTAL_ERRORS -eq 0 ]; then
    echo -e "🎉 Overall Status: ${GREEN}ALL SYSTEMS HEALTHY${NC}"
    exit 0
else
    echo -e "⚠️  Overall Status: ${RED}$TOTAL_ERRORS ISSUES DETECTED${NC}"
    echo ""
    echo "💡 Troubleshooting:"
    
    if [ $POSTGRES_STATUS -ne 0 ]; then
        echo "   - PostgreSQL: Check if container is running with 'docker-compose ps'"
    fi
    
    if [ $MONGODB_STATUS -ne 0 ]; then
        echo "   - MongoDB: Check if container is running with 'docker-compose ps'"
    fi
    
    if [ $MINIO_STATUS -ne 0 ]; then
        echo "   - Minio: Check if container is running with 'docker-compose ps'"
    fi
    
    if [ $REDIS_STATUS -ne 0 ]; then
        echo "   - Redis: Check if container is running with 'docker-compose ps'"
    fi
    
    if [ $APP_STATUS -ne 0 ]; then
        echo "   - Application: Check logs with 'docker-compose logs app'"
        echo "   - Application: Ensure all dependencies are running"
    fi
    
    exit 1
fi
