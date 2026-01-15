#!/bin/bash

# Quick Test Script for Employee Management API
# Usage: ./quick-test.sh [base_url]
# Default: http://localhost:9001

BASE_URL="${1:-http://localhost:9001}"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "Employee Management API - Quick Test"
echo "=========================================="
echo "Base URL: $BASE_URL"
echo ""

# Test 1: Health Check
echo -n "1. Health Check ... "
HEALTH=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/v1/health")
HTTP_CODE=$(echo "$HEALTH" | tail -n 1)
BODY=$(echo "$HEALTH" | sed '$d')
if [ "$HTTP_CODE" -eq 200 ]; then
    echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE)"
    echo "   Response: $BODY"
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
    echo "   Response: $BODY"
fi
echo ""

# Test 2: Login
echo -n "2. Login (Admin) ... "
LOGIN_RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "admin123"}')
HTTP_CODE=$(echo "$LOGIN_RESPONSE" | tail -n 1)
BODY=$(echo "$LOGIN_RESPONSE" | sed '$d')
if [ "$HTTP_CODE" -eq 200 ]; then
    TOKEN=$(echo "$BODY" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    if [ -n "$TOKEN" ]; then
        echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE)"
        echo "   Token: ${TOKEN:0:30}..."
    else
        echo -e "${RED}✗ FAIL${NC} (No token in response)"
    fi
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
    echo "   Response: $BODY"
    exit 1
fi
echo ""

# Test 3: Get Profile
echo -n "3. Get Profile ... "
PROFILE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/v1/auth/profile" \
  -H "Authorization: Bearer $TOKEN")
HTTP_CODE=$(echo "$PROFILE" | tail -n 1)
BODY=$(echo "$PROFILE" | sed '$d')
if [ "$HTTP_CODE" -eq 200 ]; then
    echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE)"
    EMAIL=$(echo "$BODY" | grep -o '"email":"[^"]*' | cut -d'"' -f4)
    echo "   User: $EMAIL"
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
    echo "   Response: $BODY"
fi
echo ""

# Test 4: Create Company
echo -n "4. Create Company ... "
COMPANY_RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/v1/companies" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name": "Test Company '$(date +%s)'", "description": "Quick test company"}')
HTTP_CODE=$(echo "$COMPANY_RESPONSE" | tail -n 1)
BODY=$(echo "$COMPANY_RESPONSE" | sed '$d')
if [ "$HTTP_CODE" -eq 201 ]; then
    COMPANY_ID=$(echo "$BODY" | grep -o '"id":[0-9]*' | cut -d':' -f2)
    echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE)"
    echo "   Company ID: $COMPANY_ID"
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
    echo "   Response: $BODY"
    COMPANY_ID=""
fi
echo ""

# Test 5: List Companies
echo -n "5. List Companies ... "
COMPANIES=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/v1/companies" \
  -H "Authorization: Bearer $TOKEN")
HTTP_CODE=$(echo "$COMPANIES" | tail -n 1)
BODY=$(echo "$COMPANIES" | sed '$d')
if [ "$HTTP_CODE" -eq 200 ]; then
    echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE)"
    COUNT=$(echo "$BODY" | grep -o '"data":\[.*\]' | grep -o '{"id"' | wc -l)
    echo "   Found $COUNT companies"
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
fi
echo ""

# Test 6: Unauthorized Access
echo -n "6. Unauthorized Access Test ... "
UNAUTH=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/api/v1/employees")
HTTP_CODE=$(echo "$UNAUTH" | tail -n 1)
if [ "$HTTP_CODE" -eq 401 ]; then
    echo -e "${GREEN}✓ PASS${NC} (Status: $HTTP_CODE - Correctly rejected)"
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE - Should be 401)"
fi
echo ""

echo "=========================================="
echo -e "${GREEN}Quick test completed!${NC}"
echo "=========================================="
echo ""
echo "For more comprehensive testing, see: MANUAL_TESTING.md"
echo ""
