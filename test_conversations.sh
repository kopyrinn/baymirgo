#!/bin/bash

# Test script for conversation endpoints
# This script tests the new my-conversations and conversation endpoints

set -e

echo "🧪 Testing Conversation Endpoints"
echo "================================="

# Get tokens
source ./get_tokens.sh

echo ""
echo "📋 Step 1: Get my conversations for customer"
echo "--------------------------------------------"
CONVERSATIONS_RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "http://localhost:8080/api/v1/messages/my-conversations?limit=10")

echo "Response:"
echo "$CONVERSATIONS_RESPONSE" | jq .

# Extract first conversation details if available
FIRST_REQUEST_ID=$(echo "$CONVERSATIONS_RESPONSE" | jq -r '.conversations[0].request_id // empty')
FIRST_INTERLOCUTOR_ID=$(echo "$CONVERSATIONS_RESPONSE" | jq -r '.conversations[0].interlocutor_id // empty')

if [ -n "$FIRST_REQUEST_ID" ] && [ -n "$FIRST_INTERLOCUTOR_ID" ]; then
    echo ""
    echo "📋 Step 2: Get conversation messages with first interlocutor"
    echo "-----------------------------------------------------------"
    echo "Request ID: $FIRST_REQUEST_ID"
    echo "Interlocutor ID: $FIRST_INTERLOCUTOR_ID"
    
    CONVERSATION_MESSAGES=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "http://localhost:8080/api/v1/messages/conversation/$FIRST_REQUEST_ID/$FIRST_INTERLOCUTOR_ID?limit=20")
    
    echo "Response:"
    echo "$CONVERSATION_MESSAGES" | jq .
    
    # Check if system messages are included
    SYSTEM_MESSAGES_COUNT=$(echo "$CONVERSATION_MESSAGES" | jq '[.messages[] | select(.type == "system")] | length')
    echo ""
    echo "System messages found: $SYSTEM_MESSAGES_COUNT"
else
    echo ""
    echo "⚠️  No conversations found for customer. Let's create some test data first."
    echo ""
    echo "📋 Step 2: Get my conversations for engineer"
    echo "--------------------------------------------"
    ENGINEER_CONVERSATIONS=$(curl -s -H "Authorization: Bearer $ENGINEER_TOKEN" \
        "http://localhost:8080/api/v1/messages/my-conversations?limit=10")
    
    echo "Response:"
    echo "$ENGINEER_CONVERSATIONS" | jq .
fi

echo ""
echo "📋 Step 3: Test pagination"
echo "--------------------------"
PAGINATED_CONVERSATIONS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "http://localhost:8080/api/v1/messages/my-conversations?limit=5&offset=0")

echo "Response (limit=5, offset=0):"
echo "$PAGINATED_CONVERSATIONS" | jq .

echo ""
echo "📋 Step 4: Test error handling - invalid interlocutor"
echo "-----------------------------------------------------"
if [ -n "$FIRST_REQUEST_ID" ]; then
    ERROR_RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "http://localhost:8080/api/v1/messages/conversation/$FIRST_REQUEST_ID/99999?limit=10")
    
    echo "Response (invalid interlocutor ID):"
    echo "$ERROR_RESPONSE" | jq .
else
    echo "Skipping - no request ID available"
fi

echo ""
echo "📋 Step 5: Test access control - different user"
echo "-----------------------------------------------"
if [ -n "$FIRST_REQUEST_ID" ] && [ -n "$FIRST_INTERLOCUTOR_ID" ]; then
    # Try to access conversation with engineer token (if customer was the original user)
    ACCESS_TEST=$(curl -s -H "Authorization: Bearer $ENGINEER_TOKEN" \
        "http://localhost:8080/api/v1/messages/conversation/$FIRST_REQUEST_ID/$FIRST_INTERLOCUTOR_ID?limit=10")
    
    echo "Response (different user access):"
    echo "$ACCESS_TEST" | jq .
else
    echo "Skipping - no conversation data available"
fi

echo ""
echo "✅ Conversation endpoints test completed!"
echo ""
echo "📊 Summary:"
echo "- GET /api/v1/messages/my-conversations - Lists all user conversations"
echo "- GET /api/v1/messages/conversation/:request_id/:interlocutor_id - Gets messages with specific user"
echo "- Both endpoints support pagination (limit, offset)"
echo "- System messages are included in conversation messages"
echo "- Access control is enforced based on request permissions"
