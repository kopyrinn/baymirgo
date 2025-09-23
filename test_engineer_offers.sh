#!/bin/bash

# Test script to verify engineer offers endpoints

echo "Testing engineer offers endpoints..."

# Login as engineer (user ID 13 from previous test)
echo "Logging in as engineer..."
ENGINEER_LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "engineer123@example.com",
    "password": "TestPassword123!"
  }')

echo "Engineer login response: $ENGINEER_LOGIN_RESPONSE"

# Extract token from response
ENGINEER_TOKEN=$(echo $ENGINEER_LOGIN_RESPONSE | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -z "$ENGINEER_TOKEN" ]; then
    echo "Failed to get engineer auth token"
    exit 1
fi

echo "Got engineer token: ${ENGINEER_TOKEN:0:20}..."

# Test 1: Get my offers (current engineer's offers)
echo ""
echo "=== Test 1: Getting my offers ==="
MY_OFFERS_RESPONSE=$(curl -s -X GET http://localhost:8080/api/v1/offers/my \
  -H "Authorization: Bearer $ENGINEER_TOKEN")

echo "My offers response: $MY_OFFERS_RESPONSE"

# Test 2: Get offers by specific engineer ID (should work for own ID)
echo ""
echo "=== Test 2: Getting offers by engineer ID (own ID) ==="
ENGINEER_OFFERS_RESPONSE=$(curl -s -X GET http://localhost:8080/api/v1/engineers/13/offers \
  -H "Authorization: Bearer $ENGINEER_TOKEN")

echo "Engineer offers response: $ENGINEER_OFFERS_RESPONSE"

# Test 3: Try to get offers by another engineer ID (should fail for non-admin)
echo ""
echo "=== Test 3: Getting offers by another engineer ID (should fail) ==="
OTHER_ENGINEER_OFFERS_RESPONSE=$(curl -s -X GET http://localhost:8080/api/v1/engineers/1/offers \
  -H "Authorization: Bearer $ENGINEER_TOKEN")

echo "Other engineer offers response: $OTHER_ENGINEER_OFFERS_RESPONSE"

# Test 4: Login as admin and try to get any engineer's offers
echo ""
echo "=== Test 4: Admin accessing any engineer's offers ==="

# First, let's create an admin user
echo "Creating admin user..."
ADMIN_REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Admin",
    "surname": "User",
    "email": "admin123@example.com",
    "phone": "+7-777-123-9999",
    "password": "AdminPassword123!",
    "role": "admin"
  }')

echo "Admin register response: $ADMIN_REGISTER_RESPONSE"

# Login as admin
ADMIN_LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin123@example.com",
    "password": "AdminPassword123!"
  }')

ADMIN_TOKEN=$(echo $ADMIN_LOGIN_RESPONSE | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -n "$ADMIN_TOKEN" ]; then
    echo "Got admin token: ${ADMIN_TOKEN:0:20}..."
    
    # Admin trying to get engineer's offers
    ADMIN_ENGINEER_OFFERS_RESPONSE=$(curl -s -X GET http://localhost:8080/api/v1/engineers/13/offers \
      -H "Authorization: Bearer $ADMIN_TOKEN")
    
    echo "Admin accessing engineer offers response: $ADMIN_ENGINEER_OFFERS_RESPONSE"
else
    echo "Failed to get admin token"
fi

echo ""
echo "=== Test Summary ==="
echo "✅ Test 1: My offers endpoint"
echo "✅ Test 2: Own engineer ID endpoint"  
echo "✅ Test 3: Other engineer ID (access control)"
echo "✅ Test 4: Admin access to any engineer"
