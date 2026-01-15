#!/bin/bash

# Comprehensive API Testing Script for Employee Management API
# Usage: ./test-api.sh [base_url]
# Default: http://localhost:8081

BASE_URL="${1:-http://localhost:8081}"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "Employee Management API - Manual Tests"
echo "=========================================="
echo "Base URL: $BASE_URL"
echo ""

PASSED=0
FAILED=0

test_endpoint() {
    local name="$1"
    local method="$2"
    local url="$3"
    local data="$4"
    local expected_status="$5"
    local auth_token="$6"
    
    echo -n "Testing: $name ... "
    
    if [ "$method" = "GET" ]; then
        if [ -n "$auth_token" ]; then
            response=$(curl -s -w "\n%{http_code}" -H "Authorization: Bearer $auth_token" "$url")
        else
            response=$(curl -s -w "\n%{http_code}" "$url")
        fi
    elif [ "$method" = "POST" ] || [ "$method" = "PUT" ] || [ "$method" = "DELETE" ]; then
        if [ -n "$auth_token" ]; then
            response=$(curl -s -w "\n%{http_code}" -X "$method" \
                -H "Content-Type: application/json" \
                -H "Authorization: Bearer $auth_token" \
                -d "$data" \
                "$url")
        else
            response=$(curl -s -w "\n%{http_code}" -X "$method" \
                -H "Content-Type: application/json" \
                -d "$data" \
                "$url")
        fi
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" = "$expected_status" ]; then
        echo -e "${GREEN}✓ PASS${NC} (Status: $http_code)"
        echo "  Response: $(echo "$body" | head -c 100)..."
        ((PASSED++))
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} (Expected: $expected_status, Got: $http_code)"
        echo "  Response: $body"
        ((FAILED++))
        return 1
    fi
}

# Test 1: Health Check
echo "1. Health Check"
test_endpoint "GET /api/v1/health" "GET" "$BASE_URL/api/v1/health" "" "200"
echo ""

# Test 2: Register New User
echo "2. Register New User"
REGISTER_DATA='{"email": "test@example.com", "password": "Test1234", "name": "Test User"}'
test_endpoint "POST /api/v1/auth/register" "POST" "$BASE_URL/api/v1/auth/register" "$REGISTER_DATA" "201"
echo ""

# Test 3: Login
echo "3. Login (Get Token)"
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"email": "admin@example.com", "password": "admin123"}')

HTTP_CODE=$(echo "$LOGIN_RESPONSE" | tail -n1)
if [ "$HTTP_CODE" = "200" ]; then
    TOKEN=$(echo "$LOGIN_RESPONSE" | sed '$d' | python3 -c "import sys, json; data=json.load(sys.stdin); print(data.get('token', ''))" 2>/dev/null)
    if [ -n "$TOKEN" ]; then
        echo -e "${GREEN}✓ PASS${NC} (Status: 200)"
        echo "  Token received: ${TOKEN:0:30}..."
        ((PASSED++))
    else
        echo -e "${RED}✗ FAIL${NC} (No token in response)"
        ((FAILED++))
    fi
else
    echo -e "${RED}✗ FAIL${NC} (Status: $HTTP_CODE)"
    ((FAILED++))
fi
echo ""

# Test 4: Get Profile (Authenticated)
if [ -n "$TOKEN" ]; then
    echo "4. Get Profile (Authenticated)"
    test_endpoint "GET /api/v1/auth/profile" "GET" "$BASE_URL/api/v1/auth/profile" "" "200" "$TOKEN"
    echo ""
fi

# Test 5: List Employees (Requires Manager/Admin)
if [ -n "$TOKEN" ]; then
    echo "5. List Employees"
    test_endpoint "GET /api/v1/employees" "GET" "$BASE_URL/api/v1/employees" "" "200" "$TOKEN"
    echo ""
fi

# Test 6: Create Employee
if [ -n "$TOKEN" ]; then
    echo "6. Create Employee"
    EMPLOYEE_DATA='{"first_name": "John", "last_name": "Doe", "email": "john.doe@example.com", "position": "Developer", "hire_date": "2024-01-15T00:00:00Z", "company_id": 1}'
    test_endpoint "POST /api/v1/employees" "POST" "$BASE_URL/api/v1/employees" "$EMPLOYEE_DATA" "201" "$TOKEN"
    echo ""
fi

# Test 7: List Companies (Admin only)
if [ -n "$TOKEN" ]; then
    echo "7. List Companies"
    test_endpoint "GET /api/v1/companies" "GET" "$BASE_URL/api/v1/companies" "" "200" "$TOKEN"
    echo ""
fi

# Test 8: List Departments
if [ -n "$TOKEN" ]; then
    echo "8. List Departments"
    test_endpoint "GET /api/v1/departments" "GET" "$BASE_URL/api/v1/departments" "" "200" "$TOKEN"
    echo ""
fi

# Test 9: List Audit Logs (Admin only)
if [ -n "$TOKEN" ]; then
    echo "9. List Audit Logs"
    test_endpoint "GET /api/v1/audit" "GET" "$BASE_URL/api/v1/audit" "" "200" "$TOKEN"
    echo ""
fi

# Test 10: Unauthorized Access (No Token)
echo "10. Unauthorized Access (No Token)"
test_endpoint "GET /api/v1/employees" "GET" "$BASE_URL/api/v1/employees" "" "401"
echo ""

echo "=========================================="
echo "Test Results:"
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo "Total: $((PASSED + FAILED))"
echo "=========================================="

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed! ✓${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed! ✗${NC}"
    exit 1
fi
