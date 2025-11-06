# Deployment Guide

## Docker Deployment

### Build Image

```bash
docker build -t employee-management-api .
```

### Run Container

```bash
docker run -p 8081:8080 \
  -e DATABASE_TYPE=postgres \
  -e DATABASE_URL=postgres://user:pass@host:5432/db \
  -e JWT_SECRET=your-secret-key \
  employee-management-api
```

## Docker Compose

```bash
docker-compose up -d
```

## Environment Variables

Required:
- `PORT` - Server port (default: 8081)
- `DATABASE_TYPE` - "sqlite" or "postgres"
- `DATABASE_URL` - Database connection string
- `JWT_SECRET` - JWT signing secret (min 32 chars)

Optional:
- `ENVIRONMENT` - "development" or "production"
- `ALLOWED_ORIGINS` - Comma-separated CORS origins

## Production Checklist

- [ ] Set strong JWT_SECRET
- [ ] Use PostgreSQL in production
- [ ] Configure proper CORS origins
- [ ] Set ENVIRONMENT=production
- [ ] Enable HTTPS
- [ ] Set up database backups
- [ ] Configure monitoring/logging
