#!/bin/bash

# Debug Offer Acceptance and System Message Creation
echo "🔍 Debugging Offer Acceptance and System Message Creation"
echo "========================================================="

BASE_URL="http://localhost:8080/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}🔍 Step-by-step debugging${NC}"
echo "========================="

# Check if we have tokens
if [ -z "$CUSTOMER_TOKEN" ] || [ -z "$ENGINEER_TOKEN" ]; then
    echo -e "${RED}❌ Missing tokens!${NC}"
    echo "Please set your JWT tokens:"
    echo "export CUSTOMER_TOKEN='your_customer_jwt_token'"
    echo "export ENGINEER_TOKEN='your_engineer_jwt_token'"
    echo ""
    echo "To get tokens, login via API:"
    echo "curl -X POST -H 'Content-Type: application/json' \\"
    echo "     -d '{\"email\":\"your_email\",\"password\":\"your_password\"}' \\"
    echo "     '$BASE_URL/auth/login'"
    exit 1
fi

echo -e "${GREEN}✅ Tokens are set${NC}"

# Step 1: Create a test offer first
echo ""
echo "1️⃣ Creating a test offer..."
OFFER_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $ENGINEER_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{
        "request_id": 1,
        "price": 75000,
        "description": "Test offer for debugging system messages",
        "estimated_duration": "2-3 days"
    }' \
    "$BASE_URL/offers")

echo "Offer creation response:"
echo "$OFFER_RESPONSE" | jq '.'

OFFER_ID=$(echo "$OFFER_RESPONSE" | jq -r '.data.id // empty')
if [ -z "$OFFER_ID" ] || [ "$OFFER_ID" = "null" ]; then
    echo -e "${RED}❌ Failed to create offer${NC}"
    echo "Response: $OFFER_RESPONSE"
    exit 1
fi

echo -e "${GREEN}✅ Offer created with ID: $OFFER_ID${NC}"

# Step 2: Check messages before acceptance
echo ""
echo "2️⃣ Checking messages before offer acceptance..."
MESSAGES_BEFORE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/requests/1/messages?limit=100")

echo "Messages before:"
echo "$MESSAGES_BEFORE" | jq '.count, .messages[].content'

MESSAGES_COUNT_BEFORE=$(echo "$MESSAGES_BEFORE" | jq '.count // 0')
echo "Messages count before: $MESSAGES_COUNT_BEFORE"

# Step 3: Accept the offer with detailed logging
echo ""
echo "3️⃣ Accepting offer $OFFER_ID..."
echo "POST $BASE_URL/offers/$OFFER_ID/accept"

# Start monitoring logs in background
echo "Starting log monitoring..."
tail -f /dev/null 2>/dev/null &
LOG_PID=$!

ACCEPT_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}\n" -X POST \
    -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    -H "Content-Type: application/json" \
    "$BASE_URL/offers/$OFFER_ID/accept")

echo "Accept response:"
echo "$ACCEPT_RESPONSE"

HTTP_CODE=$(echo "$ACCEPT_RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
RESPONSE_BODY=$(echo "$ACCEPT_RESPONSE" | grep -v "HTTP_CODE:")

if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ Offer accepted successfully (HTTP $HTTP_CODE)${NC}"
else
    echo -e "${RED}❌ Offer acceptance failed (HTTP $HTTP_CODE)${NC}"
    echo "Response body: $RESPONSE_BODY"
fi

# Step 4: Wait and check messages after acceptance
echo ""
echo "4️⃣ Waiting 3 seconds for system message creation..."
sleep 3

echo "Checking messages after acceptance..."
MESSAGES_AFTER=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/requests/1/messages?limit=100")

echo "Messages after:"
echo "$MESSAGES_AFTER" | jq '.count, .messages[].content'

MESSAGES_COUNT_AFTER=$(echo "$MESSAGES_AFTER" | jq '.count // 0')
echo "Messages count after: $MESSAGES_COUNT_AFTER"

# Step 5: Compare message counts
echo ""
echo "5️⃣ Comparing message counts..."
if [ "$MESSAGES_COUNT_AFTER" -gt "$MESSAGES_COUNT_BEFORE" ]; then
    NEW_MESSAGES=$((MESSAGES_COUNT_AFTER - MESSAGES_COUNT_BEFORE))
    echo -e "${GREEN}✅ $NEW_MESSAGES new message(s) created!${NC}"
    
    echo "New messages:"
    echo "$MESSAGES_AFTER" | jq '.messages[0:'"$NEW_MESSAGES"'] | .[] | {id, type, content, sender_id}'
else
    echo -e "${RED}❌ No new messages created${NC}"
    echo "Expected: System message about deal agreement"
fi

# Step 6: Check for system messages specifically
echo ""
echo "6️⃣ Looking for system messages..."
SYSTEM_MESSAGES=$(echo "$MESSAGES_AFTER" | jq '.messages[] | select(.type == "system")')

if [ -n "$SYSTEM_MESSAGES" ] && [ "$SYSTEM_MESSAGES" != "null" ]; then
    echo -e "${GREEN}✅ System messages found:${NC}"
    echo "$SYSTEM_MESSAGES" | jq '{id, content, sender_id, created_at}'
else
    echo -e "${RED}❌ No system messages found${NC}"
fi

# Step 7: Check offer status
echo ""
echo "7️⃣ Checking offer status after acceptance..."
OFFER_STATUS=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
    "$BASE_URL/offers/$OFFER_ID")

echo "Offer status:"
echo "$OFFER_STATUS" | jq '.data | {id, status, price}'

# Step 8: Direct database queries (if possible)
echo ""
echo "8️⃣ Suggested database queries for manual checking:"
echo ""
echo "-- Check messages table:"
echo "SELECT id, request_id, sender_id, receiver_id, type, content, created_at"
echo "FROM messages"
echo "WHERE request_id = 1"
echo "ORDER BY created_at DESC"
echo "LIMIT 10;"
echo ""
echo "-- Check offers table:"
echo "SELECT id, request_id, engineer_id, status, price, created_at, updated_at"
echo "FROM offers"
echo "WHERE id = $OFFER_ID;"
echo ""
echo "-- Check requests table:"
echo "SELECT id, customer_id, status, updated_at"
echo "FROM requests"
echo "WHERE id = 1;"

# Step 9: Check server logs
echo ""
echo "9️⃣ Check server logs for these patterns:"
echo ""
echo "# Look for offer acceptance logs:"
echo "grep -i 'offer accepted' server.log"
echo ""
echo "# Look for system message creation:"
echo "grep -i 'system message' server.log"
echo ""
echo "# Look for message creation errors:"
echo "grep -i 'failed to create.*message' server.log"
echo ""
echo "# Look for MessageUseCase errors:"
echo "grep -i 'messageUseCase' server.log"

echo ""
echo -e "${PURPLE}🔍 Debugging checklist:${NC}"
echo "======================"
echo "□ Offer was created successfully"
echo "□ Offer acceptance returned HTTP 200"
echo "□ Offer status changed to 'accepted'"
echo "□ Request status changed to 'active'"
echo "□ System message was created in database"
echo "□ Message count increased after acceptance"
echo "□ No errors in server logs"

echo ""
echo -e "${PURPLE}🚨 If system message is still not created:${NC}"
echo "=========================================="
echo "1. Check server logs for errors"
echo "2. Verify database constraints on messages table"
echo "3. Check if MessageUseCase is properly initialized"
echo "4. Verify user permissions for the request"
echo "5. Check if offer.Price is valid (not null/zero)"
echo "6. Ensure request exists and is accessible"

echo ""
echo -e "${GREEN}🎯 Debug completed!${NC}"
echo ""
echo "If system message is still not created, please:"
echo "1. Check the server logs"
echo "2. Run the database queries above"
echo "3. Verify the offer acceptance was successful"
