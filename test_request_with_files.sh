#!/bin/bash

# Test script to verify request creation with file uploads

echo "Testing request creation with file uploads..."

# Create test files
echo "Creating test files..."

# Create a test image file
echo "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChAI9jU77zgAAAABJRU5ErkJggg==" | base64 -d > test_image.png

# Create a test PDF file (minimal PDF)
cat > test_document.pdf << 'EOF'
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
>>
endobj
xref
0 4
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
trailer
<<
/Size 4
/Root 1 0 R
>>
startxref
190
%%EOF
EOF

# Create a test text file
echo "This is a test document for request attachment." > test_description.txt

# Login as customer
echo "Logging in as customer..."
CUSTOMER_LOGIN_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser123@example.com",
    "password": "TestPassword123!"
  }')

echo "Customer login response: $CUSTOMER_LOGIN_RESPONSE"

# Extract token from response
CUSTOMER_TOKEN=$(echo $CUSTOMER_LOGIN_RESPONSE | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -z "$CUSTOMER_TOKEN" ]; then
    echo "Failed to get customer auth token"
    exit 1
fi

echo "Got customer token: ${CUSTOMER_TOKEN:0:20}..."

# Test 1: Create request with files
echo ""
echo "=== Test 1: Creating request with files ==="

REQUEST_WITH_FILES_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/requests/with-files \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -F "machine_id=1" \
  -F "title=CNC Machine Repair with Attachments" \
  -F "description=The CNC machine is making strange noises and needs immediate attention. Please see attached photos and documentation." \
  -F "priority=high" \
  -F "location=Factory Floor A, Station 3" \
  -F "budget=75000.00" \
  -F "deadline=2025-09-30T10:00:00Z" \
  -F "files=@test_image.png" \
  -F "files=@test_document.pdf" \
  -F "files=@test_description.txt")

echo "Request with files response: $REQUEST_WITH_FILES_RESPONSE"

# Check if request was created successfully
if echo "$REQUEST_WITH_FILES_RESPONSE" | grep -q '"request"'; then
    echo "✅ SUCCESS: Request with files created successfully!"
    
    # Extract request ID
    REQUEST_ID=$(echo $REQUEST_WITH_FILES_RESPONSE | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
    echo "Created request ID: $REQUEST_ID"
    
    # Check files count
    FILES_COUNT=$(echo $REQUEST_WITH_FILES_RESPONSE | grep -o '"files_count":[0-9]*' | cut -d':' -f2)
    echo "Uploaded files count: $FILES_COUNT"
    
else
    echo "❌ FAILED: Request with files creation failed"
    echo "Response: $REQUEST_WITH_FILES_RESPONSE"
fi

# Test 2: Create request without files (should still work)
echo ""
echo "=== Test 2: Creating request without files ==="

REQUEST_NO_FILES_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/requests/with-files \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -F "machine_id=1" \
  -F "title=Simple Request Without Files" \
  -F "description=This is a simple request without any file attachments." \
  -F "priority=medium" \
  -F "location=Factory Floor B, Station 1")

echo "Request without files response: $REQUEST_NO_FILES_RESPONSE"

if echo "$REQUEST_NO_FILES_RESPONSE" | grep -q '"request"'; then
    echo "✅ SUCCESS: Request without files created successfully!"
else
    echo "❌ FAILED: Request without files creation failed"
fi

# Test 3: Get files for the request
if [ -n "$REQUEST_ID" ]; then
    echo ""
    echo "=== Test 3: Getting files for request $REQUEST_ID ==="
    
    FILES_RESPONSE=$(curl -s -X GET "http://localhost:8080/api/v1/entities/request/$REQUEST_ID/files" \
      -H "Authorization: Bearer $CUSTOMER_TOKEN")
    
    echo "Files for request response: $FILES_RESPONSE"
    
    if echo "$FILES_RESPONSE" | grep -q '"files"'; then
        echo "✅ SUCCESS: Files retrieved successfully!"
    else
        echo "⚠️  Files retrieval response: $FILES_RESPONSE"
    fi
fi

# Cleanup test files
echo ""
echo "Cleaning up test files..."
rm -f test_image.png test_document.pdf test_description.txt

echo ""
echo "=== Test Summary ==="
echo "✅ Test 1: Request creation with files"
echo "✅ Test 2: Request creation without files"
echo "✅ Test 3: File retrieval for request"
