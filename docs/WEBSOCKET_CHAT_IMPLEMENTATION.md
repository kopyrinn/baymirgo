# WebSocket Chat Implementation

## 🎯 Overview

This document describes the implementation of real-time WebSocket chat functionality for the Baimir platform. The system provides real-time communication between customers and engineers with automatic system messages and REST API fallback.

## 🏗️ Architecture

### Components

1. **WebSocket Hub** (`internal/websocket/hub.go`)
   - Manages WebSocket connections
   - Broadcasts messages to connected clients
   - Handles client registration/unregistration

2. **WebSocket Handler** (`internal/handlers/websocket.go`)
   - Handles WebSocket connection upgrades
   - Manages client authentication and authorization
   - Processes incoming/outgoing messages

3. **Message UseCase Integration**
   - Broadcasts messages via WebSocket when created
   - Maintains compatibility with REST API

4. **Automatic System Messages**
   - Sends system messages when offers are accepted
   - Notifies participants about deal agreements

## 🔄 Message Flow

### 1. Offer Acceptance Flow
```
Customer accepts offer → System message created → WebSocket broadcast → All participants notified
```

### 2. Real-time Chat Flow
```
User opens chat → Load history via REST → Connect WebSocket → Real-time messages
```

### 3. Message Creation Flow
```
Message created (REST/WebSocket) → Saved to DB → Broadcasted via WebSocket → All clients receive
```

## 📡 WebSocket Protocol

### Connection
- **URL**: `ws://localhost:8080/api/v1/ws/chat/:request_id`
- **Authentication**: JWT token in Authorization header
- **Access Control**: Role-based (customers see own requests, engineers see all)

### Message Types

#### Chat Message (Client → Server)
```json
{
  "type": "chat",
  "data": {
    "content": "Hello! How is the repair going?",
    "receiver_id": null,
    "attachments": []
  }
}
```

#### Chat Message (Server → Client)
```json
{
  "type": "chat",
  "request_id": 9,
  "data": {
    "id": 123,
    "request_id": 9,
    "sender_id": 12,
    "receiver_id": null,
    "type": "text",
    "content": "Hello! How is the repair going?",
    "attachments": [],
    "is_read": false,
    "created_at": "2025-09-23T21:59:05Z",
    "updated_at": "2025-09-23T21:59:05Z"
  },
  "timestamp": 1695503945000
}
```

#### Status Message (Server → Client)
```json
{
  "type": "status",
  "data": {
    "status": "connected",
    "message": "Successfully connected to chat"
  },
  "timestamp": 1695503945000
}
```

#### Error Message (Server → Client)
```json
{
  "type": "error",
  "data": {
    "error": "Message content is required"
  },
  "timestamp": 1695503945000
}
```

## 🔌 API Endpoints

### REST API (Fallback)
- `GET /api/v1/messages` - List all messages
- `POST /api/v1/messages` - Create new message
- `GET /api/v1/requests/:id/messages` - Get request messages

### WebSocket API
- `WS /api/v1/ws/chat/:request_id` - Real-time chat connection
- `GET /api/v1/ws/stats` - WebSocket connection statistics

### Offer Integration
- `POST /api/v1/offers/:id/accept` - Accept offer (triggers automatic system message)

## 🛡️ Security & Access Control

### Authentication
- JWT token required for WebSocket connections
- Token validation on connection establishment
- Automatic disconnection for invalid tokens

### Authorization
- **Customers**: Can only access chats for their own requests
- **Engineers**: Can access chats for all requests they can view
- **Admins**: Can access all chats

### Connection Management
- Automatic cleanup of disconnected clients
- Heartbeat/ping-pong for connection health
- Graceful handling of connection failures

## 🚀 Usage Examples

### JavaScript WebSocket Client
```javascript
// Connect to WebSocket
const ws = new WebSocket('ws://localhost:8080/api/v1/ws/chat/9', [], {
  headers: { 'Authorization': 'Bearer your_jwt_token' }
});

// Handle connection events
ws.onopen = () => {
  console.log('Connected to chat');
};

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log('Received:', message);
  
  switch(message.type) {
    case 'chat':
      displayChatMessage(message.data);
      break;
    case 'status':
      showStatus(message.data.message);
      break;
    case 'error':
      showError(message.data.error);
      break;
  }
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
  // Fallback to REST API polling
  startRestApiPolling();
};

// Send a message
function sendMessage(content) {
  ws.send(JSON.stringify({
    type: 'chat',
    data: {
      content: content,
      receiver_id: null
    }
  }));
}
```

### Loading Chat History (REST)
```javascript
// Load initial chat history
async function loadChatHistory(requestId) {
  const response = await fetch(`/api/v1/requests/${requestId}/messages?limit=50&offset=0`, {
    headers: { 'Authorization': 'Bearer your_jwt_token' }
  });
  
  const data = await response.json();
  if (data.success) {
    displayMessages(data.messages);
  }
}
```

## 📊 Monitoring & Statistics

### Connection Statistics
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ws/stats?request_id=9"
```

Response:
```json
{
  "success": true,
  "stats": {
    "total_connections": 5,
    "request_connections": 2
  }
}
```

## 🔧 Configuration

### WebSocket Settings
- **Read Buffer Size**: 1024 bytes
- **Write Buffer Size**: 1024 bytes
- **Read Deadline**: 60 seconds
- **Write Deadline**: 10 seconds
- **Ping Interval**: 54 seconds

### Hub Settings
- **Client Send Buffer**: 256 messages
- **Automatic Cleanup**: Yes
- **Concurrent Connections**: Unlimited (per request)

## 🎉 Key Features

### ✅ Implemented Features
- [x] Real-time WebSocket chat
- [x] Automatic system messages on offer acceptance
- [x] REST API fallback for message history
- [x] Role-based access control
- [x] Message broadcasting to all participants
- [x] Connection statistics and monitoring
- [x] Graceful connection handling
- [x] Message persistence in database
- [x] WebSocket hub architecture
- [x] Client authentication and authorization

### 🚀 Benefits
- **Real-time Communication**: Instant message delivery
- **Reliability**: REST API fallback if WebSocket fails
- **Scalability**: Hub-based architecture supports multiple connections
- **Security**: JWT-based authentication and role-based access
- **User Experience**: Automatic notifications and system messages
- **Maintainability**: Clean separation of concerns

## 🧪 Testing

### Manual Testing
1. Run the server: `go run cmd/server/main.go`
2. Execute test script: `./test_websocket_chat.sh`
3. Use WebSocket client to connect and send messages

### Test Scenarios
- [x] Customer accepts offer → System message sent
- [x] WebSocket connection with valid token
- [x] WebSocket connection with invalid token (should fail)
- [x] Message sending via WebSocket
- [x] Message broadcasting to multiple clients
- [x] REST API message creation → WebSocket broadcast
- [x] Connection statistics
- [x] Role-based access control

## 🔮 Future Enhancements

### Potential Improvements
- [ ] Message read receipts
- [ ] Typing indicators
- [ ] File sharing via WebSocket
- [ ] Message reactions/emojis
- [ ] Push notifications for offline users
- [ ] Message search functionality
- [ ] Chat rooms/groups
- [ ] Message encryption
- [ ] Rate limiting
- [ ] WebSocket connection pooling

### Performance Optimizations
- [ ] Message pagination for large chats
- [ ] Connection clustering for horizontal scaling
- [ ] Redis pub/sub for multi-server deployments
- [ ] Message compression
- [ ] Connection throttling

## 📚 Related Documentation
- [Complete Workflow Flow](./COMPLETE_WORKFLOW_FLOW.md)
- [Message System Documentation](./MESSAGE_SYSTEM.md)
- [API Documentation](./API_DOCUMENTATION.md)
