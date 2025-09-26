#!/bin/bash

# Script to get JWT tokens for testing
set -e

BASE_URL="http://localhost:8080/api/v1"

echo "🔐 Getting JWT tokens for testing..."
echo "=================================="

# Login as customer (assuming user exists)
echo "👤 Getting customer token..."
CUSTOMER_RESPONSE=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d '{
        "email": "customer@test.com",
        "password": "TestPassword123!"
    }' \
    "$BASE_URL/auth/login")

CUSTOMER_TOKEN=$(echo "$CUSTOMER_RESPONSE" | jq -r '.tokens.access_token // empty')

if [ -z "$CUSTOMER_TOKEN" ] || [ "$CUSTOMER_TOKEN" = "null" ]; then
    echo "❌ Failed to get customer token. Trying to register..."
    
    # Try to register customer
    REGISTER_RESPONSE=$(curl -s -X POST \
        -H "Content-Type: application/json" \
        -d '{
            "email": "customer@test.com",
            "password": "TestPassword123!",
            "name": "Test",
            "surname": "Customer",
            "phone": "+77771234567",
            "role": "customer"
        }' \
        "$BASE_URL/auth/register")
    
    CUSTOMER_TOKEN=$(echo "$REGISTER_RESPONSE" | jq -r '.tokens.access_token // empty')
    
    if [ -z "$CUSTOMER_TOKEN" ] || [ "$CUSTOMER_TOKEN" = "null" ]; then
        echo "❌ Failed to register customer"
        echo "Response: $REGISTER_RESPONSE"
        exit 1
    fi
    
    echo "✅ Customer registered and token obtained"
else
    echo "✅ Customer token obtained"
fi

# Login as engineer (assuming user exists)
echo "🔧 Getting engineer token..."
ENGINEER_RESPONSE=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d '{
        "email": "engineer@test.com",
        "password": "TestPassword123!"
    }' \
    "$BASE_URL/auth/login")

ENGINEER_TOKEN=$(echo "$ENGINEER_RESPONSE" | jq -r '.tokens.access_token // empty')

if [ -z "$ENGINEER_TOKEN" ] || [ "$ENGINEER_TOKEN" = "null" ]; then
    echo "❌ Failed to get engineer token. Trying to register..."
    
    # Try to register engineer
    REGISTER_RESPONSE=$(curl -s -X POST \
        -H "Content-Type: application/json" \
        -d '{
            "email": "engineer@test.com",
            "password": "TestPassword123!",
            "name": "Test",
            "surname": "Engineer",
            "phone": "+77771234568",
            "role": "engineer"
        }' \
        "$BASE_URL/auth/register")
    
    ENGINEER_TOKEN=$(echo "$REGISTER_RESPONSE" | jq -r '.tokens.access_token // empty')
    
    if [ -z "$ENGINEER_TOKEN" ] || [ "$ENGINEER_TOKEN" = "null" ]; then
        echo "❌ Failed to register engineer"
        echo "Response: $REGISTER_RESPONSE"
        exit 1
    fi
    
    echo "✅ Engineer registered and token obtained"
else
    echo "✅ Engineer token obtained"
fi

# Export tokens
export CUSTOMER_TOKEN="$CUSTOMER_TOKEN"
export ENGINEER_TOKEN="$ENGINEER_TOKEN"

echo ""
echo "🎉 Tokens obtained successfully!"
echo "================================"
echo "Customer token: ${CUSTOMER_TOKEN:0:50}..."
echo "Engineer token: ${ENGINEER_TOKEN:0:50}..."
echo ""
echo "💡 To use these tokens in other scripts, run:"
echo "export CUSTOMER_TOKEN='$CUSTOMER_TOKEN'"
echo "export ENGINEER_TOKEN='$ENGINEER_TOKEN'"
echo ""
echo "Or source this script:"
echo "source ./get_tokens.sh"
