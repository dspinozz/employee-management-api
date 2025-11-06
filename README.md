# Employee Management API

A comprehensive Employee Management API built with Go, featuring authentication, RBAC, multi-tenancy, and audit logging.

## Features

- **Authentication**: JWT-based authentication
- **RBAC**: Role-based access control (Admin, Manager, Employee)
- **Multi-tenancy**: Support for companies and departments
- **CRUD Operations**: Full CRUD for employees, companies, and departments
- **Audit Logging**: Complete audit trail of all actions
- **API Versioning**: RESTful API with versioning
- **Input Validation**: Comprehensive input validation
- **Rate Limiting**: Built-in rate limiting
- **CORS**: Configurable CORS support
- **Health Checks**: Database and API health checks

## Tech Stack

- **Framework**: Gin
- **ORM**: GORM
- **Authentication**: JWT-Go
- **Database**: SQLite (default) / PostgreSQL
- **Testing**: Testify

## Quick Start

### Prerequisites

- Go 1.21 or higher
- SQLite (default) or PostgreSQL

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd employee-management-api
```

2. Install dependencies:
```bash
go mod download
```

3. Copy environment file:
```bash
cp .env.example .env
```

4. Update `.env` with your configuration

5. Run the application:
```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8081`

## API Endpoints

### Public Endpoints

- `GET /api/v1/health` - Health check
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login

### Authenticated Endpoints

#### Employees (Manager/Admin)
- `GET /api/v1/employees` - List employees
- `POST /api/v1/employees` - Create employee
- `GET /api/v1/employees/:id` - Get employee
- `PUT /api/v1/employees/:id` - Update employee
- `DELETE /api/v1/employees/:id` - Delete employee

#### Companies (Admin only)
- `GET /api/v1/companies` - List companies
- `POST /api/v1/companies` - Create company
- `GET /api/v1/companies/:id` - Get company
- `PUT /api/v1/companies/:id` - Update company
- `DELETE /api/v1/companies/:id` - Delete company

#### Departments (Manager/Admin)
- `GET /api/v1/departments` - List departments
- `POST /api/v1/departments` - Create department
- `GET /api/v1/departments/:id` - Get department
- `PUT /api/v1/departments/:id` - Update department
- `DELETE /api/v1/departments/:id` - Delete department

#### Audit Logs (Admin only)
- `GET /api/v1/audit` - List audit logs
- `GET /api/v1/audit/:id` - Get audit log

## Default Credentials

- **Email**: admin@example.com
- **Password**: admin123

## Docker

### Build and Run

```bash
docker-compose up -d
```

### Stop

```bash
docker-compose down
```

## Testing

Run tests:
```bash
go test ./...
```

## License

MIT
