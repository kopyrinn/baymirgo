#!/bin/bash

# Full test script for offer acceptance and system message creation
# This script creates all necessary entities and tests the complete flow

set -e

echo "🧪 Full Test: Offer Acceptance and System Message Creation"
echo "=========================================================="

# Configuration
BASE_URL="http://localhost:8080/api/v1"
CUSTOMER_TOKEN="${CUSTOMER_TOKEN:-}"
ENGINEER_TOKEN="${ENGINEER_TOKEN:-}"

if [ -z "$CUSTOMER_TOKEN" ] || [ -z "$ENGINEER_TOKEN" ]; then
    echo "❌ Error: Please set CUSTOMER_TOKEN and ENGINEER_TOKEN environment variables"
    echo "Run: source ./get_tokens.sh"
    exit 1
fi

echo "✅ Tokens configured"

# Step 1: Create a machine (as customer)
echo ""
echo "🏭 Step 1: Creating test machine..."
UNIQUE_SERIAL="TEST-SN-2024-$(date +%s)"
MACHINE_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    -H "Content-Type: application/json" \
    -d "{
        \"name\": \"Test Machine for Offer Acceptance\",
        \"model\": \"TestModel-2024\",
        \"manufacturer\": \"TestManufacturer\",
        \"serial_number\": \"$UNIQUE_SERIAL\",
        \"year\": 2024,
        \"country\": \"Kazakhstan\",
        \"location\": \"Test Location\",
        \"description\": \"Test machine for system message verification\"
    }" \
    "$BASE_URL/machines")

MACHINE_ID=$(echo "$MACHINE_RESPONSE" | jq -r '.machine.id // empty')

if [ -z "$MACHINE_ID" ] || [ "$MACHINE_ID" = "null" ]; then
    echo "❌ Failed to create machine"
    echo "Response: $MACHINE_RESPONSE"
    exit 1
fi

echo "✅ Machine created with ID: $MACHINE_ID"

# Step 2: Create a request (as customer)
echo ""
echo "📝 Step 2: Creating test request..."
REQUEST_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    -H "Content-Type: application/json" \
    -d "{
        \"machine_id\": $MACHINE_ID,
        \"title\": \"Test Request for Offer Acceptance\",
        \"description\": \"This is a test request to verify offer acceptance flow and system message creation\",
        \"priority\": \"medium\",
        \"location\": \"Test Location\"
    }" \
    "$BASE_URL/requests")

REQUEST_ID=$(echo "$REQUEST_RESPONSE" | jq -r '.request.id // empty')

if [ -z "$REQUEST_ID" ] || [ "$REQUEST_ID" = "null" ]; then
    echo "❌ Failed to create request"
    echo "Response: $REQUEST_RESPONSE"
    exit 1
fi

echo "✅ Request created with ID: $REQUEST_ID"

# Step 3: Create an offer (as engineer)
echo ""
echo "💰 Step 3: Creating test offer..."
OFFER_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $ENGINEER_TOKEN" \
    -H "Content-Type: application/json" \
    -d "{
        \"request_id\": $REQUEST_ID,
        \"price\": 75000.50,
        \"description\": \"Test offer for system message verification\",
        \"estimated_duration\": 3
    }" \
    "$BASE_URL/offers")

OFFER_ID=$(echo "$OFFER_RESPONSE" | jq -r '.offer.id // empty')

if [ -z "$OFFER_ID" ] || [ "$OFFER_ID" = "null" ]; then
    echo "❌ Failed to create offer"
    echo "Response: $OFFER_RESPONSE"
    exit 1
fi

echo "✅ Offer created with ID: $OFFER_ID"

# Step 4: Check messages before acceptance
echo ""
echo "📨 Step 4: Checking messages before acceptance..."
MESSAGES_BEFORE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/requests/$REQUEST_ID/messages?limit=10")

MESSAGES_COUNT_BEFORE=$(echo "$MESSAGES_BEFORE" | jq -r '.messages | length')
echo "Messages before acceptance: $MESSAGES_COUNT_BEFORE"

# Step 5: Accept the offer (as customer)
echo ""
echo "🤝 Step 5: Accepting the offer..."
ACCEPT_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/offers/$OFFER_ID/accept")

ACCEPT_MESSAGE=$(echo "$ACCEPT_RESPONSE" | jq -r '.message // empty')

if [[ "$ACCEPT_MESSAGE" != *"successfully"* ]]; then
    echo "❌ Failed to accept offer"
    echo "Response: $ACCEPT_RESPONSE"
    exit 1
fi

echo "✅ Offer accepted successfully!"

# Step 6: Wait for system message creation
echo ""
echo "⏳ Step 6: Waiting for system message creation..."
sleep 3

# Step 7: Check messages after acceptance
echo ""
echo "📨 Step 7: Checking messages after acceptance..."
MESSAGES_AFTER=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/requests/$REQUEST_ID/messages?limit=10")

MESSAGES_SUCCESS=$(echo "$MESSAGES_AFTER" | jq -r '.success // false')

if [ "$MESSAGES_SUCCESS" != "true" ]; then
    echo "❌ Failed to get messages"
    echo "Response: $MESSAGES_AFTER"
    exit 1
fi

MESSAGES_COUNT_AFTER=$(echo "$MESSAGES_AFTER" | jq -r '.messages | length')
echo "Messages after acceptance: $MESSAGES_COUNT_AFTER"

# Step 8: Look for system message
echo ""
echo "🔍 Step 8: Looking for system message..."
SYSTEM_MESSAGE=$(echo "$MESSAGES_AFTER" | jq -r '.messages[] | select(.type == "system" and .sender_id == 0)')

if [ -z "$SYSTEM_MESSAGE" ] || [ "$SYSTEM_MESSAGE" = "null" ]; then
    echo "❌ System message not found!"
    echo "All messages:"
    echo "$MESSAGES_AFTER" | jq '.messages'
    
    echo ""
    echo "🔍 Debug Information:"
    echo "===================="
    echo "Messages before: $MESSAGES_COUNT_BEFORE"
    echo "Messages after: $MESSAGES_COUNT_AFTER"
    echo "Expected: System message with type='system' and sender_id=0"
    
    exit 1
fi

SYSTEM_MESSAGE_CONTENT=$(echo "$SYSTEM_MESSAGE" | jq -r '.content')
SYSTEM_MESSAGE_ID=$(echo "$SYSTEM_MESSAGE" | jq -r '.id')
SYSTEM_MESSAGE_SENDER_ID=$(echo "$SYSTEM_MESSAGE" | jq -r '.sender_id')
SYSTEM_MESSAGE_TYPE=$(echo "$SYSTEM_MESSAGE" | jq -r '.type')

echo "✅ System message found!"
echo "   Message ID: $SYSTEM_MESSAGE_ID"
echo "   Sender ID: $SYSTEM_MESSAGE_SENDER_ID"
echo "   Type: $SYSTEM_MESSAGE_TYPE"
echo "   Content: $SYSTEM_MESSAGE_CONTENT"

# Step 9: Verify offer status
echo ""
echo "📊 Step 9: Verifying offer status..."
OFFER_STATUS_RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/offers/$OFFER_ID")

OFFER_STATUS=$(echo "$OFFER_STATUS_RESPONSE" | jq -r '.offer.status // empty')

if [ "$OFFER_STATUS" != "accepted" ]; then
    echo "❌ Offer status is not 'accepted': $OFFER_STATUS"
    exit 1
fi

echo "✅ Offer status is 'accepted'"

# Step 10: Verify request status
echo ""
echo "📋 Step 10: Verifying request status..."
REQUEST_STATUS_RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/requests/$REQUEST_ID")

REQUEST_STATUS=$(echo "$REQUEST_STATUS_RESPONSE" | jq -r '.request.status // empty')

if [ "$REQUEST_STATUS" != "active" ]; then
    echo "❌ Request status is not 'active': $REQUEST_STATUS"
    exit 1
fi

echo "✅ Request status is 'active'"

# Summary
echo ""
echo "🎉 ALL TESTS PASSED!"
echo "===================="
echo "✅ Machine created: ID $MACHINE_ID"
echo "✅ Request created: ID $REQUEST_ID"
echo "✅ Offer created: ID $OFFER_ID"
echo "✅ Offer accepted successfully"
echo "✅ System message created: ID $SYSTEM_MESSAGE_ID"
echo "✅ Offer status changed to 'accepted'"
echo "✅ Request status changed to 'active'"
echo ""
echo "📨 System Message Details:"
echo "   ID: $SYSTEM_MESSAGE_ID"
echo "   Type: $SYSTEM_MESSAGE_TYPE"
echo "   Sender ID: $SYSTEM_MESSAGE_SENDER_ID (0 = system)"
echo "   Content: $SYSTEM_MESSAGE_CONTENT"
echo ""
echo "🚀 The complete offer acceptance flow with system message creation is working correctly!"
echo ""
echo "🧹 Cleanup (optional):"
echo "   Machine ID: $MACHINE_ID"
echo "   Request ID: $REQUEST_ID"
echo "   Offer ID: $OFFER_ID"
echo "   Message ID: $SYSTEM_MESSAGE_ID"
