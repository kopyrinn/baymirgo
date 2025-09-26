#!/bin/bash

# Test WebSocket Chat Implementation
# This script demonstrates the complete WebSocket chat flow

set -e

echo "🚀 Testing WebSocket Chat Implementation"
echo "========================================"

# Configuration
BASE_URL="http://localhost:8080/api/v1"
WS_URL="ws://localhost:8080/api/v1/ws"

# Test tokens (replace with real tokens)
CUSTOMER_TOKEN="your_customer_token_here"
ENGINEER_TOKEN="your_engineer_token_here"

# Test data
REQUEST_ID=9
OFFER_ID=5

echo ""
echo "📋 Test Flow:"
echo "1. Customer accepts offer (triggers automatic system message)"
echo "2. Load chat history via REST API"
echo "3. Connect to WebSocket for real-time chat"
echo "4. Send messages via WebSocket"
echo "5. Verify WebSocket stats"

echo ""
echo "🎯 Step 1: Customer accepts offer (triggers automatic system message)"
echo "POST $BASE_URL/offers/$OFFER_ID/accept"

if [ "$CUSTOMER_TOKEN" != "your_customer_token_here" ]; then
    curl -X POST \
        -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        -H "Content-Type: application/json" \
        "$BASE_URL/offers/$OFFER_ID/accept" | jq '.'
else
    echo "⚠️  Please set CUSTOMER_TOKEN to test offer acceptance"
fi

echo ""
echo "📚 Step 2: Load chat history via REST API"
echo "GET $BASE_URL/requests/$REQUEST_ID/messages"

if [ "$CUSTOMER_TOKEN" != "your_customer_token_here" ]; then
    curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/requests/$REQUEST_ID/messages?limit=10&offset=0" | jq '.'
else
    echo "⚠️  Please set CUSTOMER_TOKEN to test message history"
fi

echo ""
echo "🔌 Step 3: WebSocket Connection Instructions"
echo "To connect to WebSocket chat:"
echo "URL: $WS_URL/chat/$REQUEST_ID"
echo "Headers: Authorization: Bearer <your_token>"
echo ""
echo "Example JavaScript WebSocket connection:"
echo "const ws = new WebSocket('$WS_URL/chat/$REQUEST_ID', [], {"
echo "  headers: { 'Authorization': 'Bearer <your_token>' }"
echo "});"
echo ""
echo "ws.onopen = () => console.log('Connected to chat');"
echo "ws.onmessage = (event) => {"
echo "  const message = JSON.parse(event.data);"
echo "  console.log('Received:', message);"
echo "};"
echo ""
echo "// Send a chat message"
echo "ws.send(JSON.stringify({"
echo "  type: 'chat',"
echo "  data: {"
echo "    content: 'Hello from WebSocket!',"
echo "    receiver_id: null"
echo "  }"
echo "}));"

echo ""
echo "📊 Step 4: Check WebSocket connection stats"
echo "GET $BASE_URL/ws/stats"

if [ "$CUSTOMER_TOKEN" != "your_customer_token_here" ]; then
    curl -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        "$BASE_URL/ws/stats?request_id=$REQUEST_ID" | jq '.'
else
    echo "⚠️  Please set CUSTOMER_TOKEN to test WebSocket stats"
fi

echo ""
echo "💬 Step 5: Send a regular message via REST (will be broadcasted via WebSocket)"
echo "POST $BASE_URL/messages"

if [ "$ENGINEER_TOKEN" != "your_engineer_token_here" ]; then
    curl -X POST \
        -H "Authorization: Bearer $ENGINEER_TOKEN" \
        -H "Content-Type: application/json" \
        -d '{
            "request_id": '$REQUEST_ID',
            "content": "Hello! I have started working on your request. I will keep you updated on the progress.",
            "type": "text"
        }' \
        "$BASE_URL/messages" | jq '.'
else
    echo "⚠️  Please set ENGINEER_TOKEN to test message sending"
fi

echo ""
echo "🎉 WebSocket Chat Implementation Complete!"
echo ""
echo "📝 Key Features Implemented:"
echo "✅ Automatic system message when offer is accepted"
echo "✅ WebSocket real-time chat for request participants"
echo "✅ REST API fallback for loading message history"
echo "✅ Role-based access control for WebSocket connections"
echo "✅ Message broadcasting to all connected clients"
echo "✅ Connection statistics and monitoring"
echo ""
echo "🔧 Usage Instructions:"
echo "1. Set CUSTOMER_TOKEN and ENGINEER_TOKEN variables"
echo "2. Start the server: go run cmd/server/main.go"
echo "3. Run this script to test the flow"
echo "4. Use WebSocket client to connect for real-time chat"
echo ""
echo "📡 WebSocket Message Format:"
echo "{"
echo "  \"type\": \"chat|notification|status|error\","
echo "  \"request_id\": $REQUEST_ID,"
echo "  \"data\": { /* message data */ },"
echo "  \"timestamp\": 1234567890123"
echo "}"
echo ""
echo "🌟 Benefits:"
echo "• Real-time communication between customers and engineers"
echo "• Automatic notifications when offers are accepted"
echo "• Fallback to REST API if WebSocket connection fails"
echo "• Scalable architecture with WebSocket hub"
echo "• Full message history preservation"

echo ""
echo "🔗 API Endpoints:"
echo "REST Messages:"
echo "  GET    $BASE_URL/messages                    - List all messages"
echo "  POST   $BASE_URL/messages                    - Create new message"
echo "  GET    $BASE_URL/requests/:id/messages       - Get request messages"
echo ""
echo "WebSocket:"
echo "  WS     $WS_URL/chat/:request_id              - Real-time chat"
echo "  GET    $BASE_URL/ws/stats                    - Connection stats"
echo ""
echo "Offers:"
echo "  POST   $BASE_URL/offers/:id/accept           - Accept offer (triggers system message)"
