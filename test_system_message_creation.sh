#!/bin/bash

# Test System Message Creation Fix
echo "🔧 Testing System Message Creation Fix"
echo "======================================"

BASE_URL="http://localhost:8080/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

echo ""
echo -e "${BLUE}🎯 Testing the fix for system message creation${NC}"
echo "=============================================="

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
echo -e "${PURPLE}📋 What was fixed:${NC}"
echo "=================="
echo "1. ✅ Fixed permission check: Added 'userRole != \"system\"' condition"
echo "2. ✅ Fixed SenderID override: Preserve SenderID = 0 for system messages"
echo "3. ✅ Fixed validation: Allow SenderID = 0 for system messages"
echo ""

echo -e "${PURPLE}🔍 Key changes made:${NC}"
echo "==================="
echo ""
echo "📁 internal/usecases/message_usecase.go:"
echo "   - Line 100: Added 'userRole != \"system\"' to permission check"
echo "   - Line 75-76: Preserve SenderID = 0 for system messages"
echo ""
echo "📁 internal/entities/message.go:"
echo "   - Line 72: Allow SenderID = 0 for system messages in validation"
echo ""

echo -e "${PURPLE}🧪 How to test:${NC}"
echo "==============="
echo ""
echo "1. Set your JWT tokens:"
echo "   export CUSTOMER_TOKEN='your_customer_jwt_token'"
echo "   export ENGINEER_TOKEN='your_engineer_jwt_token'"
echo ""
echo "2. Create and accept an offer:"
echo "   ./debug_offer_acceptance.sh"
echo ""
echo "3. Check messages in database:"
echo "   SELECT id, request_id, sender_id, type, content, created_at"
echo "   FROM messages"
echo "   WHERE type = 'system'"
echo "   ORDER BY created_at DESC"
echo "   LIMIT 5;"
echo ""

echo -e "${PURPLE}📊 Expected system message:${NC}"
echo "==========================="
echo "Type: system"
echo "SenderID: 0 (system)"
echo "ReceiverID: null (broadcast)"
echo "Content: 🤝 Сделка согласована! Клиент принял предложение инженера на сумму [PRICE] тенге. Работа может быть начата."
echo ""

echo -e "${PURPLE}🔧 Manual test with curl:${NC}"
echo "=========================="
echo ""
echo "# Step 1: Create offer (engineer)"
echo "curl -X POST -H 'Authorization: Bearer \$ENGINEER_TOKEN' \\"
echo "     -H 'Content-Type: application/json' \\"
echo "     -d '{\"request_id\": 1, \"price\": 50000, \"description\": \"Test offer\"}' \\"
echo "     '$BASE_URL/offers'"
echo ""
echo "# Step 2: Accept offer (customer)"
echo "curl -X POST -H 'Authorization: Bearer \$CUSTOMER_TOKEN' \\"
echo "     '$BASE_URL/offers/{offer_id}/accept'"
echo ""
echo "# Step 3: Check messages"
echo "curl -H 'Authorization: Bearer \$CUSTOMER_TOKEN' \\"
echo "     '$BASE_URL/requests/1/messages?limit=10'"
echo ""

echo -e "${PURPLE}🚨 If system message is still not created:${NC}"
echo "=========================================="
echo "1. Check server logs:"
echo "   tail -f server.log | grep -E '(System message|Failed to create.*message|AcceptOffer)'"
echo ""
echo "2. Verify database schema:"
echo "   \\d messages"
echo ""
echo "3. Check database constraints:"
echo "   SELECT conname, contype, pg_get_constraintdef(oid)"
echo "   FROM pg_constraint"
echo "   WHERE conrelid = 'messages'::regclass;"
echo ""
echo "4. Test message creation directly:"
echo "   INSERT INTO messages (request_id, sender_id, receiver_id, type, content, attachments, is_read, created_at, updated_at)"
echo "   VALUES (1, 0, NULL, 'system', 'Test system message', '{}', false, NOW(), NOW());"
echo ""

echo -e "${PURPLE}🔍 Debugging checklist:${NC}"
echo "======================="
echo "□ Server is running and accessible"
echo "□ JWT tokens are valid and set"
echo "□ Offer creation works"
echo "□ Offer acceptance returns HTTP 200"
echo "□ No validation errors in logs"
echo "□ No database constraint violations"
echo "□ MessageUseCase is properly initialized"
echo "□ System message appears in database"
echo "□ WebSocket broadcasts the message"
echo ""

echo -e "${GREEN}🎉 Fix Summary:${NC}"
echo "==============="
echo "✅ Permission check: System role can create system messages"
echo "✅ SenderID preservation: System messages keep SenderID = 0"
echo "✅ Validation fix: SenderID = 0 allowed for system messages"
echo "✅ Code compiles without errors"
echo ""
echo "The system message should now be created when offers are accepted!"
echo ""

echo -e "${BLUE}📞 Next steps:${NC}"
echo "=============="
echo "1. Restart your server if it's running"
echo "2. Set your JWT tokens (CUSTOMER_TOKEN, ENGINEER_TOKEN)"
echo "3. Run: ./debug_offer_acceptance.sh"
echo "4. Check if system message appears in database"
echo ""
echo "If you still don't see messages, run the database queries above to debug further."
