#!/bin/bash
# Quick API Test - Port 8081

BASE="http://localhost:8081/api/v1"

echo "=== Quick API Tests ==="
echo "Port: 8081"
echo ""

# Health
echo "1. Health Check:"
curl -s $BASE/health && echo -e "\n"

# Login
echo "2. Login:"
TOKEN=$(curl -s -X POST $BASE/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}' \
  | grep -o '"token":"[^"]*' | cut -d'"' -f4)
echo "Token: ${TOKEN:0:30}..."
echo ""

# Profile
if [ -n "$TOKEN" ]; then
    echo "3. Profile:"
    curl -s $BASE/auth/profile -H "Authorization: Bearer $TOKEN" && echo -e "\n"
fi
