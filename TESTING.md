# Testing Strategy

## Unit Tests

Unit tests are located alongside source files with `_test.go` suffix.

### Running Unit Tests

```bash
go test ./...
```

### Test Coverage

```bash
go test -cover ./...
```

## Integration Tests

Integration tests verify end-to-end workflows including database interactions.

### Running Integration Tests

```bash
go test -tags=integration ./...
```

## Manual Testing

See `MANUAL_TESTING_GUIDE.md` for step-by-step manual testing instructions.

## CI/CD

Tests run automatically on push/PR via GitHub Actions (`.github/workflows/test.yml`).
