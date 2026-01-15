# Manual Testing Guide for Employee Management API

## Prerequisites

1. **Start the API server:**
   ```bash
   cd /Users/david/employee-management-api
   /usr/local/go/bin/go build -buildvcs=false ./cmd/api
   ./api
   ```
   
   Or with a custom port:
   ```bash
   PORT=9001 ./api
   ```

2. **Default Configuration:**
   - Port: `9001` (or set via `PORT` environment variable)
   - Base URL: `http://localhost:9001`
   - Database: SQLite (default) at `./employee.db`
   - Default admin: `admin@example.com` / `admin123`

---

## Step-by-Step Manual Testing Commands

### 1. Health Check (Public Endpoint)

```bash
curl -X GET http://localhost:9001/api/v1/health
```

**Expected Response:**
```json
{"status":"ok"}
```

---

### 2. Register a New User (Public Endpoint)

```bash
curl -X POST http://localhost:9001/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "Password123",
    "name": "Test User",
    "role": "employee"
  }'
```

**Expected Response:** `201 Created` with user details

**Test Invalid Email:**
```bash
curl -X POST http://localhost:9001/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "invalid-email",
    "password": "Password123",
    "name": "Test User"
  }'
```

**Expected Response:** `400 Bad Request` with error message

---

### 3. Login and Get Token

```bash
# Login as default admin
curl -X POST http://localhost:9001/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

**Expected Response:** `200 OK` with token:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "admin@example.com",
    "name": "Admin User",
    "role": "admin"
  }
}
```

**Save the token for subsequent requests:**
```bash
TOKEN=$(curl -s -X POST http://localhost:9001/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "admin123"}' | \
  grep -o '"token":"[^"]*' | cut -d'"' -f4)
echo "Token: $TOKEN"
```

---

### 4. Get User Profile (Authenticated)

```bash
curl -X GET http://localhost:9001/api/v1/auth/profile \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response:** `200 OK` with user profile

**Test Without Token (Should Fail):**
```bash
curl -X GET http://localhost:9001/api/v1/auth/profile
```

**Expected Response:** `401 Unauthorized`

---

### 5. Create a Company (Admin Only)

```bash
curl -X POST http://localhost:9001/api/v1/companies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Acme Corporation",
    "description": "A test company"
  }'
```

**Expected Response:** `201 Created` with company details

**Save Company ID:**
```bash
COMPANY_ID=$(curl -s -X POST http://localhost:9001/api/v1/companies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name": "Acme Corp", "description": "Test"}' | \
  grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "Company ID: $COMPANY_ID"
```

---

### 6. List Companies (Admin Only)

```bash
curl -X GET http://localhost:9001/api/v1/companies \
  -H "Authorization: Bearer $TOKEN"
```

**With Pagination:**
```bash
curl -X GET "http://localhost:9001/api/v1/companies?page=1&limit=10" \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response:** `200 OK` with paginated company list

---

### 7. Get Company by ID (Admin Only)

```bash
curl -X GET http://localhost:9001/api/v1/companies/$COMPANY_ID \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response:** `200 OK` with company details

---

### 8. Create a Department (Manager/Admin Only)

```bash
curl -X POST http://localhost:9001/api/v1/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Engineering",
    "description": "Software Engineering Department",
    "company_id": '$COMPANY_ID'
  }'
```

**Save Department ID:**
```bash
DEPT_ID=$(curl -s -X POST http://localhost:9001/api/v1/departments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{\"name\": \"Engineering\", \"description\": \"Test\", \"company_id\": $COMPANY_ID}" | \
  grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "Department ID: $DEPT_ID"
```

---

### 9. Create an Employee (Manager/Admin Only)

```bash
curl -X POST http://localhost:9001/api/v1/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "+1-555-0123",
    "position": "Software Engineer",
    "salary": 75000.00,
    "hire_date": "2024-01-15T00:00:00Z",
    "company_id": '$COMPANY_ID',
    "department_id": '$DEPT_ID'
  }'
```

**Save Employee ID:**
```bash
EMP_ID=$(curl -s -X POST http://localhost:9001/api/v1/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "{\"first_name\": \"Jane\", \"last_name\": \"Smith\", \"email\": \"jane@example.com\", \"position\": \"Engineer\", \"hire_date\": \"2024-01-15T00:00:00Z\", \"company_id\": $COMPANY_ID, \"department_id\": $DEPT_ID}" | \
  grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "Employee ID: $EMP_ID"
```

---

### 10. List Employees (Manager/Admin Only)

```bash
# List all employees
curl -X GET http://localhost:9001/api/v1/employees \
  -H "Authorization: Bearer $TOKEN"

# Filter by company
curl -X GET "http://localhost:9001/api/v1/employees?company_id=$COMPANY_ID" \
  -H "Authorization: Bearer $TOKEN"

# Filter by department
curl -X GET "http://localhost:9001/api/v1/employees?department_id=$DEPT_ID" \
  -H "Authorization: Bearer $TOKEN"

# With pagination
curl -X GET "http://localhost:9001/api/v1/employees?page=1&limit=5" \
  -H "Authorization: Bearer $TOKEN"
```

---

### 11. Get Employee by ID (Manager/Admin Only)

```bash
curl -X GET http://localhost:9001/api/v1/employees/$EMP_ID \
  -H "Authorization: Bearer $TOKEN"
```

---

### 12. Update Employee (Manager/Admin Only)

```bash
curl -X PUT http://localhost:9001/api/v1/employees/$EMP_ID \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "first_name": "Jane",
    "salary": 80000.00
  }'
```

**Expected Response:** `200 OK` with updated employee

---

### 13. List Departments (Manager/Admin Only)

```bash
curl -X GET http://localhost:9001/api/v1/departments \
  -H "Authorization: Bearer $TOKEN"

# Filter by company
curl -X GET "http://localhost:9001/api/v1/departments?company_id=$COMPANY_ID" \
  -H "Authorization: Bearer $TOKEN"
```

---

### 14. Get Audit Logs (Admin Only)

```bash
curl -X GET http://localhost:9001/api/v1/audit \
  -H "Authorization: Bearer $TOKEN"

# Filter by user
curl -X GET "http://localhost:9001/api/v1/audit?user_id=1" \
  -H "Authorization: Bearer $TOKEN"

# Filter by resource
curl -X GET "http://localhost:9001/api/v1/audit?resource=employee" \
  -H "Authorization: Bearer $TOKEN"
```

---

### 15. Delete Employee (Manager/Admin Only)

```bash
curl -X DELETE http://localhost:9001/api/v1/employees/$EMP_ID \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response:** `200 OK` with success message

---

### 16. Delete Company (Admin Only)

```bash
curl -X DELETE http://localhost:9001/api/v1/companies/$COMPANY_ID \
  -H "Authorization: Bearer $TOKEN"
```

---

## Complete Test Script

Save this as `test-api-manual.sh` and run it:

```bash
#!/bin/bash

BASE_URL="http://localhost:9001"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo "=== Employee Management API Manual Tests ==="
echo ""

# 1. Health Check
echo "1. Testing Health Check..."
curl -s -X GET "$BASE_URL/api/v1/health" | jq .
echo ""

# 2. Login
echo "2. Logging in as admin..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "admin123"}')
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.token')
echo "Token obtained: ${TOKEN:0:20}..."
echo ""

# 3. Get Profile
echo "3. Getting user profile..."
curl -s -X GET "$BASE_URL/api/v1/auth/profile" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo ""

# 4. Create Company
echo "4. Creating company..."
COMPANY_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/companies" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name": "Test Company", "description": "A test company"}')
COMPANY_ID=$(echo $COMPANY_RESPONSE | jq -r '.id')
echo "Company created with ID: $COMPANY_ID"
echo ""

# 5. List Companies
echo "5. Listing companies..."
curl -s -X GET "$BASE_URL/api/v1/companies" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo ""

echo -e "${GREEN}Basic tests completed!${NC}"
```

Make it executable:
```bash
chmod +x test-api-manual.sh
./test-api-manual.sh
```

---

## Testing Error Cases

### Invalid Token
```bash
curl -X GET http://localhost:9001/api/v1/employees \
  -H "Authorization: Bearer invalid_token_here"
```
**Expected:** `401 Unauthorized`

### Missing Required Fields
```bash
curl -X POST http://localhost:9001/api/v1/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"first_name": "John"}'
```
**Expected:** `400 Bad Request` with validation errors

### Unauthorized Access (Employee Role)
```bash
# Register as employee
curl -X POST http://localhost:9001/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "employee@example.com", "password": "Password123", "name": "Employee", "role": "employee"}'

# Login as employee
EMP_TOKEN=$(curl -s -X POST http://localhost:9001/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "employee@example.com", "password": "Password123"}' | \
  jq -r '.token')

# Try to create company (should fail)
curl -X POST http://localhost:9001/api/v1/companies \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $EMP_TOKEN" \
  -d '{"name": "Test"}'
```
**Expected:** `403 Forbidden`

---

## Notes

- All timestamps should be in ISO 8601 format: `2024-01-15T00:00:00Z`
- The API uses JWT tokens for authentication
- Tokens expire after a set time (check JWT configuration)
- Rate limiting: 100 requests per minute (configurable)
- Database is SQLite by default (file: `./employee.db`)
- Default admin credentials: `admin@example.com` / `admin123`

---

## Troubleshooting

**Port already in use:**
```bash
# Find process using port 9001
lsof -i:9001

# Kill it if needed
kill -9 <PID>

# Or use a different port
PORT=9002 ./api
```

**Database locked:**
```bash
# Stop the API server
pkill -f "./api"

# Remove database file to start fresh (WARNING: deletes all data)
rm employee.db

# Restart server
./api
```

**Connection refused:**
- Ensure the API server is running: `ps aux | grep "./api"`
- Check the port: `lsof -i:9001`
- Verify firewall settings
