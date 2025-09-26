#!/bin/bash

# Test Offer Acceptance and System Message Creation
echo "🔧 Testing Offer Acceptance and System Message Creation"
echo "======================================================="

BASE_URL="http://localhost:8080/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

# Check server availability
echo "🔍 Checking server availability..."
if curl -s "$BASE_URL/../health" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Server is available${NC}"
else
    echo -e "${RED}❌ Server is not available${NC}"
    echo "Please start the server: go run cmd/server/main.go"
    exit 1
fi

echo ""
echo -e "${BLUE}📋 Testing Offer Acceptance Flow${NC}"
echo "================================="

# Test tokens (replace with real tokens)
CUSTOMER_TOKEN="${CUSTOMER_TOKEN:-}"
ENGINEER_TOKEN="${ENGINEER_TOKEN:-}"

if [ -z "$CUSTOMER_TOKEN" ] || [ -z "$ENGINEER_TOKEN" ]; then
    echo -e "${YELLOW}⚠️  CUSTOMER_TOKEN and ENGINEER_TOKEN not set${NC}"
    echo "Set tokens for testing:"
    echo "export CUSTOMER_TOKEN='your_customer_token'"
    echo "export ENGINEER_TOKEN='your_engineer_token'"
    echo ""
fi

# Test data
REQUEST_ID="${REQUEST_ID:-1}"
OFFER_ID="${OFFER_ID:-1}"

echo "Using REQUEST_ID=$REQUEST_ID, OFFER_ID=$OFFER_ID"
echo ""

# Step 1: Check current messages count
echo "1️⃣ Checking current messages for request $REQUEST_ID..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    MESSAGES_BEFORE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/$REQUEST_ID/messages?limit=100" | jq '.count // 0')
    echo "Messages before acceptance: $MESSAGES_BEFORE"
else
    echo -e "${YELLOW}⚠️  Skipping message count check (no CUSTOMER_TOKEN)${NC}"
    MESSAGES_BEFORE=0
fi

echo ""

# Step 2: Check offer details
echo "2️⃣ Checking offer details..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    echo "GET $BASE_URL/offers/$OFFER_ID"
    OFFER_RESPONSE=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/offers/$OFFER_ID")
    echo "Offer details:"
    echo "$OFFER_RESPONSE" | jq '.'
    
    OFFER_STATUS=$(echo "$OFFER_RESPONSE" | jq -r '.data.status // "unknown"')
    OFFER_PRICE=$(echo "$OFFER_RESPONSE" | jq -r '.data.price // 0')
    echo "Current offer status: $OFFER_STATUS"
    echo "Offer price: $OFFER_PRICE тенге"
else
    echo -e "${YELLOW}⚠️  Skipping offer check (no CUSTOMER_TOKEN)${NC}"
fi

echo ""

# Step 3: Accept the offer
echo "3️⃣ Accepting offer $OFFER_ID..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    echo "POST $BASE_URL/offers/$OFFER_ID/accept"
    ACCEPT_RESPONSE=$(curl -s -X POST \
        -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        -H "Content-Type: application/json" \
        "$BASE_URL/offers/$OFFER_ID/accept")
    
    echo "Accept response:"
    echo "$ACCEPT_RESPONSE" | jq '.'
    
    # Check if acceptance was successful
    if echo "$ACCEPT_RESPONSE" | grep -q "accepted successfully"; then
        echo -e "${GREEN}✅ Offer accepted successfully${NC}"
    else
        echo -e "${RED}❌ Offer acceptance failed${NC}"
        echo "Response: $ACCEPT_RESPONSE"
    fi
else
    echo -e "${YELLOW}⚠️  Skipping offer acceptance (no CUSTOMER_TOKEN)${NC}"
fi

echo ""

# Step 4: Wait a moment for system message creation
echo "4️⃣ Waiting for system message creation..."
sleep 2

# Step 5: Check messages after acceptance
echo "5️⃣ Checking messages after acceptance..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    MESSAGES_AFTER=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/$REQUEST_ID/messages?limit=100" | jq '.count // 0')
    echo "Messages after acceptance: $MESSAGES_AFTER"
    
    if [ "$MESSAGES_AFTER" -gt "$MESSAGES_BEFORE" ]; then
        echo -e "${GREEN}✅ New message(s) created! ($((MESSAGES_AFTER - MESSAGES_BEFORE)) new message(s))${NC}"
        
        # Get the latest messages
        echo ""
        echo "📨 Latest messages:"
        curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
            "$BASE_URL/requests/$REQUEST_ID/messages?limit=5" | jq '.messages[] | {id, type, content, sender_id, created_at}'
    else
        echo -e "${RED}❌ No new messages created${NC}"
        echo "Expected: System message about deal agreement"
    fi
else
    echo -e "${YELLOW}⚠️  Skipping message check (no CUSTOMER_TOKEN)${NC}"
fi

echo ""

# Step 6: Check all messages to find system messages
echo "6️⃣ Looking for system messages..."
if [ "$CUSTOMER_TOKEN" != "" ]; then
    echo "Searching for system messages (type='system'):"
    SYSTEM_MESSAGES=$(curl -s -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/$REQUEST_ID/messages?limit=100" | \
        jq '.messages[] | select(.type == "system") | {id, content, created_at}')
    
    if [ -n "$SYSTEM_MESSAGES" ] && [ "$SYSTEM_MESSAGES" != "null" ]; then
        echo -e "${GREEN}✅ System messages found:${NC}"
        echo "$SYSTEM_MESSAGES"
    else
        echo -e "${RED}❌ No system messages found${NC}"
    fi
else
    echo -e "${YELLOW}⚠️  Skipping system message search (no CUSTOMER_TOKEN)${NC}"
fi

echo ""

# Step 7: Check server logs for errors
echo "7️⃣ Checking for potential issues..."
echo ""
echo -e "${PURPLE}🔍 Potential issues to check:${NC}"
echo "1. Check server logs for errors:"
echo "   tail -f server.log | grep -E '(Failed to create system message|System message created|AcceptOffer)'"
echo ""
echo "2. Verify offer status in database:"
echo "   SELECT * FROM offers WHERE id = $OFFER_ID;"
echo ""
echo "3. Check messages table:"
echo "   SELECT * FROM messages WHERE request_id = $REQUEST_ID ORDER BY created_at DESC LIMIT 5;"
echo ""
echo "4. Verify MessageUseCase is not nil:"
echo "   Look for 'messageUseCase is nil' in logs"

echo ""
echo -e "${PURPLE}🧪 Manual Test Steps:${NC}"
echo "==================="
echo "1. Set your tokens:"
echo "   export CUSTOMER_TOKEN='your_jwt_token'"
echo "   export ENGINEER_TOKEN='your_jwt_token'"
echo ""
echo "2. Create a test offer first (if needed):"
echo "   curl -X POST -H 'Authorization: Bearer \$ENGINEER_TOKEN' \\"
echo "        -H 'Content-Type: application/json' \\"
echo "        -d '{\"request_id\": $REQUEST_ID, \"price\": 50000, \"description\": \"Test offer\"}' \\"
echo "        '$BASE_URL/offers'"
echo ""
echo "3. Run this script again:"
echo "   ./test_offer_acceptance.sh"

echo ""
echo -e "${PURPLE}📊 Expected System Message:${NC}"
echo "=========================="
echo "Type: system"
echo "Content: 🤝 Сделка согласована! Клиент принял предложение инженера на сумму [PRICE] тенге. Работа может быть начата."
echo "Sender ID: 0 (system)"
echo "Receiver ID: null (broadcast)"

echo ""
echo -e "${GREEN}🎯 Test completed!${NC}"
echo ""
echo "If no system message was created, check:"
echo "• Server logs for errors"
echo "• Database constraints"
echo "• MessageUseCase initialization"
echo "• Offer acceptance permissions"
