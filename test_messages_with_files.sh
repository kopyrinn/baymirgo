#!/bin/bash

# Test Messages with Files API
echo "🔧 Testing Messages with Files API"
echo "=================================="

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
echo -e "${BLUE}📋 Messages with Files API Testing${NC}"
echo "=================================="

# Test tokens (replace with real tokens)
CUSTOMER_TOKEN="${CUSTOMER_TOKEN:-}"
ENGINEER_TOKEN="${ENGINEER_TOKEN:-}"

if [ -z "$CUSTOMER_TOKEN" ] || [ -z "$ENGINEER_TOKEN" ]; then
    echo -e "${YELLOW}⚠️  CUSTOMER_TOKEN and ENGINEER_TOKEN not set${NC}"
    echo "Set tokens for full testing:"
    echo "export CUSTOMER_TOKEN='your_customer_token'"
    echo "export ENGINEER_TOKEN='your_engineer_token'"
    echo ""
fi

# Create test files
echo -e "${BLUE}📁 Creating test files...${NC}"
mkdir -p test_files

# Create a test text file
echo "This is a test document for message attachment" > test_files/test_document.txt

# Create a test image (simple text file with image extension for testing)
echo "Fake image content for testing" > test_files/test_image.jpg

# Create a test PDF (simple text file with PDF extension for testing)
echo "Fake PDF content for testing" > test_files/test_report.pdf

echo -e "${GREEN}✅ Test files created${NC}"

echo ""
echo -e "${PURPLE}🧪 API Endpoint Tests${NC}"
echo "===================="

# Test 1: Basic endpoint availability
echo ""
echo "1️⃣ Testing endpoint availability (without token - should return 401):"
echo "POST $BASE_URL/messages/with-files"
RESPONSE=$(curl -s -X POST "$BASE_URL/messages/with-files" \
    -F "request_id=11" \
    -F "content=Test message" \
    -F "files=@test_files/test_document.txt")
echo "Response: $RESPONSE"

if echo "$RESPONSE" | grep -q "unauthorized"; then
    echo -e "${GREEN}✅ Correctly returns unauthorized error${NC}"
else
    echo -e "${RED}❌ Unexpected response${NC}"
fi

# Test 2: Test with token (if available)
if [ "$CUSTOMER_TOKEN" != "" ]; then
    echo ""
    echo "2️⃣ Testing message creation with files (Customer token):"
    echo "POST $BASE_URL/messages/with-files"

    RESPONSE=$(curl -s -X POST \
        -H "Authorization: Bearer $CUSTOMER_TOKEN" \
        -F "request_id=11" \
        -F "receiver_id=12" \
        -F "type=file" \
        -F "content=Test message with file attachment" \
        -F "files=@test_files/test_document.txt" \
        "$BASE_URL/messages/with-files")

    echo "Response: $RESPONSE"

    if echo "$RESPONSE" | grep -q "success.*true"; then
        echo -e "${GREEN}✅ Message with file created successfully${NC}"
        FILES_COUNT=$(echo "$RESPONSE" | grep -o '"files_count":[0-9]*' | cut -d':' -f2)
        echo "Files uploaded: $FILES_COUNT"
    else
        echo -e "${YELLOW}⚠️  Message creation failed (check token and request_id)${NC}"
    fi
else
    echo ""
    echo "2️⃣ Skipping authenticated tests (no CUSTOMER_TOKEN)"
fi

# Test 3: Multiple files test
if [ "$ENGINEER_TOKEN" != "" ]; then
    echo ""
    echo "3️⃣ Testing multiple files upload (Engineer token):"

    RESPONSE=$(curl -s -X POST \
        -H "Authorization: Bearer $ENGINEER_TOKEN" \
        -F "request_id=11" \
        -F "type=file" \
        -F "content=Multiple files: document, image, and report" \
        -F "files=@test_files/test_document.txt" \
        -F "files=@test_files/test_image.jpg" \
        -F "files=@test_files/test_report.pdf" \
        "$BASE_URL/messages/with-files")

    echo "Response: $RESPONSE"

    if echo "$RESPONSE" | grep -q "success.*true"; then
        echo -e "${GREEN}✅ Multiple files uploaded successfully${NC}"
        FILES_COUNT=$(echo "$RESPONSE" | grep -o '"files_count":[0-9]*' | cut -d':' -f2)
        echo "Files uploaded: $FILES_COUNT"
    else
        echo -e "${YELLOW}⚠️  Multiple files upload failed${NC}"
    fi
else
    echo ""
    echo "3️⃣ Skipping multiple files test (no ENGINEER_TOKEN)"
fi

echo ""
echo -e "${PURPLE}📋 API Usage Examples${NC}"
echo "===================="

echo ""
echo "🔗 Single file upload:"
echo "curl -X POST \\"
echo "  -H \"Authorization: Bearer \$TOKEN\" \\"
echo "  -F \"request_id=11\" \\"
echo "  -F \"receiver_id=12\" \\"
echo "  -F \"type=image\" \\"
echo "  -F \"content=Repair progress photo\" \\"
echo "  -F \"files=@repair_photo.jpg\" \\"
echo "  \"$BASE_URL/messages/with-files\""

echo ""
echo "🔗 Multiple files upload:"
echo "curl -X POST \\"
echo "  -H \"Authorization: Bearer \$TOKEN\" \\"
echo "  -F \"request_id=11\" \\"
echo "  -F \"content=Repair documentation\" \\"
echo "  -F \"files=@report.pdf\" \\"
echo "  -F \"files=@before.jpg\" \\"
echo "  -F \"files=@after.jpg\" \\"
echo "  \"$BASE_URL/messages/with-files\""

echo ""
echo "🔗 Broadcast message with file:"
echo "curl -X POST \\"
echo "  -H \"Authorization: Bearer \$TOKEN\" \\"
echo "  -F \"request_id=11\" \\"
echo "  -F \"type=file\" \\"
echo "  -F \"content=Updated specifications for everyone\" \\"
echo "  -F \"files=@specifications.pdf\" \\"
echo "  \"$BASE_URL/messages/with-files\""

echo ""
echo -e "${PURPLE}🌐 JavaScript Example${NC}"
echo "==================="
echo "const formData = new FormData();"
echo "formData.append('request_id', '11');"
echo "formData.append('receiver_id', '12');"
echo "formData.append('type', 'image');"
echo "formData.append('content', 'Repair completed!');"
echo "formData.append('files', fileInput.files[0]);"
echo ""
echo "fetch('/api/v1/messages/with-files', {"
echo "  method: 'POST',"
echo "  headers: { 'Authorization': 'Bearer ' + token },"
echo "  body: formData"
echo "})"
echo ".then(response => response.json())"
echo ".then(data => console.log('Success:', data));"

echo ""
echo -e "${PURPLE}📊 Supported File Types${NC}"
echo "======================"
echo "Images:    JPEG, PNG, GIF, WebP"
echo "Documents: PDF, TXT, DOC, DOCX, XLS, XLSX"
echo "Archives:  ZIP, RAR"
echo "Media:     MP4, AVI, QuickTime, MP3, WAV, OGG"
echo "Max size:  100MB per file"

echo ""
echo -e "${PURPLE}🔄 WebSocket Integration${NC}"
echo "======================="
echo "Messages with files automatically:"
echo "• Save to database with attachment paths"
echo "• Upload files to storage (Minio/S3)"
echo "• Broadcast via WebSocket to participants"
echo "• Update message with actual file paths"

echo ""
echo -e "${PURPLE}🔐 Security Features${NC}"
echo "=================="
echo "• JWT authentication required"
echo "• Role-based access control"
echo "• File type validation (MIME type)"
echo "• File size limits (100MB)"
echo "• Secure file storage"
echo "• Request participant validation"

echo ""
echo -e "${PURPLE}🚀 Related Endpoints${NC}"
echo "=================="
echo "GET    $BASE_URL/requests/{id}/messages     - Get message history"
echo "POST   $BASE_URL/messages                   - Send text-only message"
echo "WS     ws://localhost:8080/api/v1/ws/chat/{request_id} - Real-time chat"
echo "GET    $BASE_URL/files/{id}                 - Get file details"
echo "GET    $BASE_URL/files/{id}/download        - Download file"

# Cleanup test files
echo ""
echo -e "${BLUE}🧹 Cleaning up test files...${NC}"
rm -rf test_files
echo -e "${GREEN}✅ Test files cleaned up${NC}"

echo ""
echo -e "${GREEN}🎉 Messages with Files API testing completed!${NC}"
echo ""
echo -e "${BLUE}📚 Documentation:${NC}"
echo "• docs/API_MESSAGES_WITH_FILES.md - Complete API documentation"
echo "• docs/WEBSOCKET_CHAT_IMPLEMENTATION.md - WebSocket integration"
echo "• docs/COMPLETE_WORKFLOW_FLOW.md - Full workflow with chat"

echo ""
echo -e "${YELLOW}💡 Next Steps:${NC}"
echo "1. Set CUSTOMER_TOKEN and ENGINEER_TOKEN for full testing"
echo "2. Test with real image/document files"
echo "3. Verify WebSocket message broadcasting"
echo "4. Test file download functionality"
echo "5. Check file storage in Minio/S3"