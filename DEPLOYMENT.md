# Deployment Guide

## Docker Deployment

### Build and Run with Docker

```bash
# Build the image
docker build -t employee-management-api:latest .

# Run the container
docker run -p 8080:8080 \
  -e DATABASE_TYPE=postgres \
  -e DATABASE_URL="host=host.docker.internal user=postgres password=postgres dbname=employee_management port=5432 sslmode=disable" \
  -e JWT_SECRET=your-secret-key \
  employee-management-api:latest
```

### Docker Compose (Recommended)

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api

# Stop services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

## Environment Variables

Create a `.env` file or set environment variables:

```env
PORT=8080
DATABASE_TYPE=postgres
DATABASE_URL=host=localhost user=postgres password=postgres dbname=employee_management port=5432 sslmode=disable
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRATION_HOURS=24
ENVIRONMENT=production
ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
```

## Production Deployment

### Prerequisites
- Go 1.21+ (for building)
- PostgreSQL (or SQLite for development)
- Docker (optional)

### Build for Production

```bash
# Build binary
make build

# Or manually
go build -o bin/api ./cmd/api
```

### Run Production Server

```bash
./bin/api
```

## Health Check

The API includes a health check endpoint:

```bash
curl http://localhost:8080/health
```

Returns:
- `200 OK` - Service and database are healthy
- `503 Service Unavailable` - Database connection failed

## Database Setup

The application automatically runs migrations on startup. No manual migration needed.

For PostgreSQL:
```bash
# Create database
createdb employee_management

# The app will create tables automatically
```

## Security Checklist

Before deploying to production:

- [ ] Change `JWT_SECRET` to a strong random string
- [ ] Set `ALLOWED_ORIGINS` to your actual domain(s)
- [ ] Use strong database passwords
- [ ] Enable HTTPS/TLS
- [ ] Set `ENVIRONMENT=production`
- [ ] Review and set appropriate rate limits
- [ ] Disable default admin creation (`CREATE_DEFAULT_ADMIN=false`)

## Monitoring

### Health Check Endpoint
- `GET /health` - Check service and database health

### Logs
Application logs are output to stdout/stderr. In production, redirect to a logging service.

## Scaling

The application is stateless and can be scaled horizontally:

1. Run multiple instances behind a load balancer
2. Use a shared PostgreSQL database
3. Ensure all instances use the same `JWT_SECRET`

## Troubleshooting

### Database Connection Issues
- Check `DATABASE_URL` format
- Verify database is accessible
- Check firewall rules

### Port Already in Use
- Change `PORT` environment variable
- Or stop the process using port 8080

### Migration Issues
- Check database permissions
- Verify database exists
- Check connection string

