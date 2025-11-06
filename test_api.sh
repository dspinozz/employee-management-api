#!/bin/bash

# Employee Management API - Curl Testing Script
# Port: 8081
# Base URL: http://localhost:8081/api/v1

BASE_URL="http://localhost:8081/api/v1"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "Employee Management API - Test Suite"
echo "Port: 8081"
echo "=========================================="
echo ""

# Test 1: Health Check
echo -e "${YELLOW}Test 1: Health Check${NC}"
echo "GET $BASE_URL/health"
RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" $BASE_URL/health)
HTTP_CODE=$(echo "$RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed '/HTTP_CODE/d')
if [ "$HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ PASS${NC} - Status: $HTTP_CODE"
    echo "Response: $BODY"
else
    echo -e "${RED}❌ FAIL${NC} - Status: $HTTP_CODE"
    echo "Response: $BODY"
fi
echo ""

# Test 2: Register New User
echo -e "${YELLOW}Test 2: Register New User${NC}"
echo "POST $BASE_URL/auth/register"
REGISTER_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST $BASE_URL/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "TestPass123",
    "name": "Test User",
    "role": "employee"
  }')
REGISTER_HTTP_CODE=$(echo "$REGISTER_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
REGISTER_BODY=$(echo "$REGISTER_RESPONSE" | sed '/HTTP_CODE/d')
if [ "$REGISTER_HTTP_CODE" = "201" ] || [ "$REGISTER_HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ PASS${NC} - Status: $REGISTER_HTTP_CODE"
    echo "Response: $REGISTER_BODY"
else
    echo -e "${YELLOW}⚠️  Status: $REGISTER_HTTP_CODE${NC} (may already exist)"
    echo "Response: $REGISTER_BODY"
fi
echo ""

# Test 3: Login as Admin
echo -e "${YELLOW}Test 3: Login as Admin${NC}"
echo "POST $BASE_URL/auth/login"
LOGIN_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }')
LOGIN_HTTP_CODE=$(echo "$LOGIN_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
LOGIN_BODY=$(echo "$LOGIN_RESPONSE" | sed '/HTTP_CODE/d')
if [ "$LOGIN_HTTP_CODE" = "200" ]; then
    echo -e "${GREEN}✅ PASS${NC} - Status: $LOGIN_HTTP_CODE"
    TOKEN=$(echo "$LOGIN_BODY" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    if [ -n "$TOKEN" ]; then
        echo "Token received: ${TOKEN:0:30}..."
        echo "$TOKEN" > /tmp/api_token.txt
        echo "Token saved to /tmp/api_token.txt"
    else
        echo -e "${RED}❌ No token in response${NC}"
    fi
    echo "Response: $LOGIN_BODY"
else
    echo -e "${RED}❌ FAIL${NC} - Status: $LOGIN_HTTP_CODE"
    echo "Response: $LOGIN_BODY"
fi
echo ""

# Test 4: Get Profile (requires auth)
if [ -f /tmp/api_token.txt ]; then
    TOKEN=$(cat /tmp/api_token.txt)
    echo -e "${YELLOW}Test 4: Get Profile (Authenticated)${NC}"
    echo "GET $BASE_URL/auth/profile"
    PROFILE_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" $BASE_URL/auth/profile \
      -H "Authorization: Bearer $TOKEN")
    PROFILE_HTTP_CODE=$(echo "$PROFILE_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
    PROFILE_BODY=$(echo "$PROFILE_RESPONSE" | sed '/HTTP_CODE/d')
    if [ "$PROFILE_HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✅ PASS${NC} - Status: $PROFILE_HTTP_CODE"
        echo "Response: $PROFILE_BODY"
    else
        echo -e "${RED}❌ FAIL${NC} - Status: $PROFILE_HTTP_CODE"
        echo "Response: $PROFILE_BODY"
    fi
    echo ""
fi

# Test 5: Create Company (requires admin)
if [ -f /tmp/api_token.txt ]; then
    TOKEN=$(cat /tmp/api_token.txt)
    echo -e "${YELLOW}Test 5: Create Company (Admin)${NC}"
    echo "POST $BASE_URL/companies"
    COMPANY_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST $BASE_URL/companies \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "name": "Acme Corporation",
        "description": "Test company for API testing"
      }')
    COMPANY_HTTP_CODE=$(echo "$COMPANY_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
    COMPANY_BODY=$(echo "$COMPANY_RESPONSE" | sed '/HTTP_CODE/d')
    if [ "$COMPANY_HTTP_CODE" = "201" ] || [ "$COMPANY_HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✅ PASS${NC} - Status: $COMPANY_HTTP_CODE"
        COMPANY_ID=$(echo "$COMPANY_BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
        if [ -n "$COMPANY_ID" ]; then
            echo "$COMPANY_ID" > /tmp/company_id.txt
            echo "Company ID: $COMPANY_ID"
        fi
        echo "Response: $COMPANY_BODY"
    else
        echo -e "${RED}❌ FAIL${NC} - Status: $COMPANY_HTTP_CODE"
        echo "Response: $COMPANY_BODY"
    fi
    echo ""
fi

# Test 6: List Companies
if [ -f /tmp/api_token.txt ]; then
    TOKEN=$(cat /tmp/api_token.txt)
    echo -e "${YELLOW}Test 6: List Companies${NC}"
    echo "GET $BASE_URL/companies"
    LIST_RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" $BASE_URL/companies \
      -H "Authorization: Bearer $TOKEN")
    LIST_HTTP_CODE=$(echo "$LIST_RESPONSE" | grep "HTTP_CODE" | cut -d: -f2)
    LIST_BODY=$(echo "$LIST_RESPONSE" | sed '/HTTP_CODE/d')
    if [ "$LIST_HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✅ PASS${NC} - Status: $LIST_HTTP_CODE"
        echo "Response: $LIST_BODY"
    else
        echo -e "${RED}❌ FAIL${NC} - Status: $LIST_HTTP_CODE"
        echo "Response: $LIST_BODY"
    fi
    echo ""
fi

echo "=========================================="
echo "Test Suite Complete"
echo "=========================================="
