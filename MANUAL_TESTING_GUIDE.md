# Manual Testing Guide

## Prerequisites

1. Server running on `http://localhost:8081`
2. Default admin user: `admin@example.com` / `admin123`

## Step 1: Health Check

```bash
curl http://localhost:8081/api/v1/health
```

Expected: `{"status":"healthy","service":"employee-management-api"}`

## Step 2: Register New User

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "manager@example.com",
    "password": "Manager123",
    "name": "Manager User",
    "role": "manager"
  }'
```

## Step 3: Login

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

Save the token from response.

## Step 4: Get Profile

```bash
curl http://localhost:8081/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Step 5: Create Company

```bash
curl -X POST http://localhost:8081/api/v1/companies \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme Corp",
    "description": "A test company"
  }'
```

Save the company ID.

## Step 6: Create Department

```bash
curl -X POST http://localhost:8081/api/v1/departments \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Engineering",
    "description": "Software Engineering",
    "company_id": 1
  }'
```

## Step 7: Create Employee

```bash
curl -X POST http://localhost:8081/api/v1/employees \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "position": "Software Engineer",
    "salary": 100000,
    "hire_date": "2024-01-01T00:00:00Z",
    "company_id": 1,
    "department_id": 1
  }'
```

## Step 8: List Employees

```bash
curl http://localhost:8081/api/v1/employees \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Step 9: View Audit Logs

```bash
curl http://localhost:8081/api/v1/audit \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Expected Results

- All requests should return appropriate status codes
- JWT tokens should be valid for 24 hours
- RBAC should enforce proper permissions
- Audit logs should capture all actions
