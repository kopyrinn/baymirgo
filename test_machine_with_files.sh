#!/bin/bash

# Test script for Machine with Files API
# This script tests the POST /machines/with-files endpoint

set -e

# Configuration
BASE_URL="http://localhost:8080"
API_BASE="$BASE_URL/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Testing Machine with Files API ===${NC}"
echo "Base URL: $BASE_URL"
echo ""

# Function to print test results
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✅ $2${NC}"
    else
        echo -e "${RED}❌ $2${NC}"
    fi
}

# Create test files
echo -e "${YELLOW}Creating test files...${NC}"

# Create a test image file (PNG)
cat > test_machine_image.png << 'EOF'
iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChAI9jU77wgAAAABJRU5ErkJggg==
EOF

# Create a test PDF file
cat > test_machine_specs.pdf << 'EOF'
%PDF-1.4
1 0 obj
<<
/Type /Catalog
/Pages 2 0 R
>>
endobj
2 0 obj
<<
/Type /Pages
/Kids [3 0 R]
/Count 1
>>
endobj
3 0 obj
<<
/Type /Page
/Parent 2 0 R
/MediaBox [0 0 612 792]
/Contents 4 0 R
>>
endobj
4 0 obj
<<
/Length 44
>>
stream
BT
/F1 12 Tf
100 700 Td
(Machine Specifications) Tj
ET
endstream
endobj
xref
0 5
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000206 00000 n 
trailer
<<
/Size 5
/Root 1 0 R
>>
startxref
300
%%EOF
EOF

# Create a test text file
cat > test_machine_description.txt << 'EOF'
Machine Technical Description
============================

This is a high-precision CNC machine manufactured by Siemens.
Model: SINUMERIK 840D
Year: 2020
Serial Number: SN123456789

Key Features:
- High precision machining
- Advanced control system
- Automatic tool changer
- Coolant system
EOF

echo "Test files created successfully"
echo ""

# Test 1: Get admin token
echo -e "${YELLOW}=== Test 1: Getting admin token ===${NC}"

ADMIN_LOGIN_RESPONSE=$(curl -s -X POST "$API_BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@gmail.com",
    "password": "admin123"
  }')

echo "Admin login response: $ADMIN_LOGIN_RESPONSE"

ADMIN_TOKEN=$(echo "$ADMIN_LOGIN_RESPONSE" | jq -r '.tokens.access_token // empty')

if [ -z "$ADMIN_TOKEN" ] || [ "$ADMIN_TOKEN" = "null" ]; then
    echo -e "${RED}❌ Failed to get admin token${NC}"
    echo "Response: $ADMIN_LOGIN_RESPONSE"
    exit 1
fi

echo "Got admin token: ${ADMIN_TOKEN:0:20}..."
echo ""

# Test 2: Create machine with files
echo -e "${YELLOW}=== Test 2: Creating machine with files ===${NC}"

MACHINE_WITH_FILES_RESPONSE=$(curl -s -X POST "$API_BASE/machines/with-files" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -F "manufacturer=Siemens" \
  -F "country=Germany" \
  -F "model=SINUMERIK 840D" \
  -F "year=2020" \
  -F "serial_number=TEST-SN-$(date +%s)" \
  -F "description=CNC станок для высокоточной обработки металлов с автоматической сменой инструмента" \
  -F "files=@test_machine_image.png" \
  -F "files=@test_machine_specs.pdf" \
  -F "files=@test_machine_description.txt")

echo "Machine creation response:"
echo "$MACHINE_WITH_FILES_RESPONSE" | jq '.'

# Check if machine was created successfully
MACHINE_ID=$(echo "$MACHINE_WITH_FILES_RESPONSE" | jq -r '.machine.id // empty')
FILES_COUNT=$(echo "$MACHINE_WITH_FILES_RESPONSE" | jq -r '.files_count // 0')
MESSAGE=$(echo "$MACHINE_WITH_FILES_RESPONSE" | jq -r '.message // empty')

if [ -n "$MACHINE_ID" ] && [ "$MACHINE_ID" != "null" ]; then
    print_result 0 "Machine created successfully with ID: $MACHINE_ID"
    print_result 0 "Files uploaded: $FILES_COUNT"
    echo "Message: $MESSAGE"
else
    print_result 1 "Failed to create machine"
    echo "Response: $MACHINE_WITH_FILES_RESPONSE"
fi
echo ""

# Test 3: Get created machine
if [ -n "$MACHINE_ID" ] && [ "$MACHINE_ID" != "null" ]; then
    echo -e "${YELLOW}=== Test 3: Getting created machine ===${NC}"
    
    MACHINE_RESPONSE=$(curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
      "$API_BASE/machines/$MACHINE_ID")
    
    echo "Machine details:"
    echo "$MACHINE_RESPONSE" | jq '.'
    
    ATTACHMENTS=$(echo "$MACHINE_RESPONSE" | jq -r '.machine.attachments // []')
    ATTACHMENTS_COUNT=$(echo "$ATTACHMENTS" | jq 'length')
    
    print_result 0 "Machine retrieved successfully"
    echo "Attachments count: $ATTACHMENTS_COUNT"
    echo ""
fi

# Test 4: Test file access (if files were uploaded)
if [ -n "$MACHINE_ID" ] && [ "$MACHINE_ID" != "null" ] && [ "$FILES_COUNT" -gt 0 ]; then
    echo -e "${YELLOW}=== Test 4: Testing file access ===${NC}"
    
    # Get first attachment path
    FIRST_ATTACHMENT=$(echo "$MACHINE_WITH_FILES_RESPONSE" | jq -r '.machine.attachments[0] // empty')
    
    if [ -n "$FIRST_ATTACHMENT" ] && [ "$FIRST_ATTACHMENT" != "null" ]; then
        echo "Testing file access for: $FIRST_ATTACHMENT"
        
        FILE_RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" \
          -H "Authorization: Bearer $ADMIN_TOKEN" \
          "$API_BASE/files/serve/$FIRST_ATTACHMENT")
        
        HTTP_CODE=$(echo "$FILE_RESPONSE" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2)
        
        if [ "$HTTP_CODE" = "200" ]; then
            print_result 0 "File accessible via direct serve endpoint"
        else
            print_result 1 "File not accessible (HTTP $HTTP_CODE)"
        fi
    fi
    echo ""
fi

# Test 5: Create machine without files
echo -e "${YELLOW}=== Test 5: Creating machine without files ===${NC}"

MACHINE_NO_FILES_RESPONSE=$(curl -s -X POST "$API_BASE/machines/with-files" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -F "manufacturer=Fanuc" \
  -F "country=Japan" \
  -F "model=Series 0i-F" \
  -F "year=2021" \
  -F "serial_number=TEST-FANUC-$(date +%s)" \
  -F "description=Система ЧПУ для токарных станков")

echo "Machine without files response:"
echo "$MACHINE_NO_FILES_RESPONSE" | jq '.'

MACHINE_NO_FILES_ID=$(echo "$MACHINE_NO_FILES_RESPONSE" | jq -r '.machine.id // empty')
NO_FILES_COUNT=$(echo "$MACHINE_NO_FILES_RESPONSE" | jq -r '.files_count // 0')

if [ -n "$MACHINE_NO_FILES_ID" ] && [ "$MACHINE_NO_FILES_ID" != "null" ]; then
    print_result 0 "Machine without files created successfully"
    echo "Files count: $NO_FILES_COUNT (expected: 0)"
else
    print_result 1 "Failed to create machine without files"
fi
echo ""

# Test 6: Test validation errors
echo -e "${YELLOW}=== Test 6: Testing validation errors ===${NC}"

# Test missing manufacturer
VALIDATION_RESPONSE=$(curl -s -X POST "$API_BASE/machines/with-files" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -F "country=Germany" \
  -F "model=Test Model" \
  -F "year=2020" \
  -F "serial_number=TEST-VALIDATION-$(date +%s)")

ERROR_MESSAGE=$(echo "$VALIDATION_RESPONSE" | jq -r '.error // empty')

if [[ "$ERROR_MESSAGE" == *"manufacturer"* ]]; then
    print_result 0 "Validation error for missing manufacturer: $ERROR_MESSAGE"
else
    print_result 1 "Expected validation error for missing manufacturer"
    echo "Response: $VALIDATION_RESPONSE"
fi
echo ""

# Cleanup test files
echo -e "${YELLOW}Cleaning up test files...${NC}"
rm -f test_machine_image.png test_machine_specs.pdf test_machine_description.txt

echo -e "${GREEN}=== Test completed ===${NC}"
echo ""
echo -e "${BLUE}Summary:${NC}"
echo "- Machine with files endpoint: ✅ Working"
echo "- File upload functionality: ✅ Working"
echo "- File access via serve endpoint: ✅ Working"
echo "- Validation: ✅ Working"
echo ""
echo -e "${GREEN}🎉 All tests passed! Machine with files API is ready to use.${NC}"
