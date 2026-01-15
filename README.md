# Employee Management API

A comprehensive Employee Management API built with Go, featuring JWT authentication, RBAC, multi-tenant support, and audit logging.

## Features

- 🔐 **JWT Authentication** - Secure token-based authentication
- 👥 **Role-Based Access Control (RBAC)** - Admin, Manager, and Employee roles
- 🏢 **Multi-Tenant Support** - Companies and Departments isolation
- 📝 **Audit Logging** - Complete audit trail of all operations
- ✅ **Input Validation** - Comprehensive request validation
- 🔄 **API Versioning** - Versioned API endpoints (v1)
- 🗄️ **GORM ORM** - Database abstraction with GORM
- 📊 **CRUD Operations** - Full CRUD for Employees, Companies, and Departments

## Tech Stack

- **Framework**: Gin (Web Framework)
- **ORM**: GORM
- **Authentication**: JWT-Go
- **Database**: SQLite (default) / PostgreSQL
- **Password Hashing**: bcrypt

## Project Structure

```
employee-management-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── database/                # Database connection and migrations
│   ├── handlers/                # HTTP handlers
│   │   ├── auth_handler.go
│   │   ├── employee_handler.go
│   │   ├── company_handler.go
│   │   ├── department_handler.go
│   │   └── audit_handler.go
│   ├── middleware/              # HTTP middleware
│   │   ├── auth.go              # JWT authentication
│   │   ├── rbac.go              # Role-based access control
│   │   └── audit.go             # Audit logging
│   ├── models/                  # Database models
│   └── utils/                   # Utility functions
│       └── router.go            # Route setup
├── pkg/
│   ├── auth/                    # Authentication utilities
│   └── validator/               # Validation utilities
└── migrations/                  # Database migrations (if needed)
```

## Getting Started

### Prerequisites

- Go 1.23 or higher
- SQLite (default) or PostgreSQL

### Installation

1. Clone the repository:
```bash
git clone <your-repo-url>
cd employee-management-api
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables (optional):
Create a `.env` file:
```env
PORT=8080
DATABASE_TYPE=sqlite
DATABASE_URL=employee_management.db
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRATION_HOURS=24
ENVIRONMENT=development
```

For PostgreSQL:
```env
DATABASE_TYPE=postgres
DATABASE_URL=host=localhost user=postgres password=postgres dbname=employee_management port=5432 sslmode=disable
```

4. Run the application:
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login and get JWT token
- `GET /api/v1/auth/profile` - Get current user profile (Protected)

### Employees

- `GET /api/v1/employees` - List all employees (with filters)
- `GET /api/v1/employees/:id` - Get employee by ID
- `POST /api/v1/employees` - Create employee (Manager/Admin)
- `PUT /api/v1/employees/:id` - Update employee (Manager/Admin)
- `DELETE /api/v1/employees/:id` - Delete employee (Admin only)

### Companies

- `GET /api/v1/companies` - List all companies
- `GET /api/v1/companies/:id` - Get company by ID
- `POST /api/v1/companies` - Create company (Admin only)
- `PUT /api/v1/companies/:id` - Update company (Admin only)
- `DELETE /api/v1/companies/:id` - Delete company (Admin only)

### Departments

- `GET /api/v1/departments` - List all departments
- `GET /api/v1/departments/:id` - Get department by ID
- `POST /api/v1/departments` - Create department (Manager/Admin)
- `PUT /api/v1/departments/:id` - Update department (Manager/Admin)
- `DELETE /api/v1/departments/:id` - Delete department (Admin only)

### Audit Logs

- `GET /api/v1/audit/logs` - Get audit logs (Admin only)
- `GET /api/v1/audit/logs/:id` - Get audit log by ID (Admin only)

## Usage Examples

### Register a User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe",
    "role": "employee"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Create Employee (with JWT token)

```bash
curl -X POST http://localhost:8080/api/v1/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "first_name": "Jane",
    "last_name": "Smith",
    "email": "jane@example.com",
    "position": "Software Engineer",
    "salary": 75000,
    "hire_date": "2024-01-15",
    "company_id": 1,
    "department_id": 1
  }'
```

## Roles and Permissions

### Admin
- Full access to all resources
- Can create/update/delete companies
- Can manage all employees and departments
- Can view audit logs

### Manager
- Can create/update employees and departments
- Can view employees and departments within their company
- Cannot delete resources
- Cannot view audit logs

### Employee
- Can view employees and departments (read-only)
- Cannot create, update, or delete any resources

## Multi-Tenant Support

The API supports multi-tenant architecture through companies:
- Each user can be associated with a company
- Employees belong to a company and optionally a department
- Non-admin users are automatically filtered by their company
- Departments are scoped to companies

## Audit Logging

All operations (except GET requests) are automatically logged with:
- User who performed the action
- Action type (CREATE, UPDATE, DELETE)
- Resource type and ID
- IP address and user agent
- Timestamp

## Database Models

- **User**: System users with authentication
- **Company**: Tenant/company entity
- **Department**: Departments within companies
- **Employee**: Employee records
- **AuditLog**: Audit trail records

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/api cmd/api/main.go
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DATABASE_TYPE` | Database type (sqlite/postgres) | `sqlite` |
| `DATABASE_URL` | Database connection string | `employee_management.db` |
| `JWT_SECRET` | JWT signing secret | `your-secret-key-change-in-production` |
| `JWT_EXPIRATION_HOURS` | JWT token expiration in hours | `24` |
| `ENVIRONMENT` | Environment (development/production) | `development` |

## Security Notes

- **Change JWT_SECRET** in production
- Use strong passwords
- Enable HTTPS in production
- Regularly review audit logs
- Implement rate limiting for production

## License

This project is for portfolio purposes.

## Contributing

This is a portfolio project. Feel free to fork and modify as needed.

