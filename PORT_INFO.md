# Port Information

## API Server Port

**Port: 8081**

### Status
- ✅ Port 8081 is configured for the API server
- ✅ Port is open and server is running
- ✅ No port contention detected

### Configuration
- Default port: 8081 (changed from 8080 due to Cursor using 8080)
- Configurable via `.env` file: `PORT=8081`
- Base URL: `http://localhost:8081`
- API Base: `http://localhost:8081/api/v1`

## Web UI

**❌ No Web UI Exists**

This is a **REST API only** project. There is no web user interface.

### Access Methods
- **API Endpoints**: Use `curl`, Postman, or any HTTP client
- **Testing**: Use provided `test_api.sh` script
- **Documentation**: See `README.md` and `MANUAL_TESTING_GUIDE.md`

## Port Conflicts

### Port 8080
- ⚠️ Occupied by Cursor (development tool)
- This is why we use port 8081

### Port 3000
- ✅ Available (typically used for frontend apps, but none exists here)

## Testing

Run the test script:
```bash
./test_api.sh
```

Or quick test:
```bash
./QUICK_TEST.sh
```

## API Endpoints

All endpoints are at: `http://localhost:8081/api/v1/`

- `GET /health` - Health check
- `POST /auth/register` - Register user
- `POST /auth/login` - Login
- `GET /auth/profile` - Get profile (auth required)
- `GET /companies` - List companies (admin)
- `POST /companies` - Create company (admin)
- `GET /employees` - List employees (manager/admin)
- `POST /employees` - Create employee (manager/admin)
- And more... (see README.md)
