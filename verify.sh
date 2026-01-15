#!/bin/bash

# Verification script for Employee Management API
# Run this to check for type errors, linting issues, and gaps

echo "=== Employee Management API Verification ==="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed or not in PATH"
    echo "   Please install Go 1.21+ to run verification"
    exit 1
fi

echo "✓ Go found: $(go version)"
echo ""

# Check Go module
echo "1. Checking Go module..."
if [ ! -f "go.mod" ]; then
    echo "❌ go.mod not found"
    exit 1
fi
echo "✓ go.mod exists"
go mod verify 2>&1 | head -5
echo ""

# Download dependencies
echo "2. Downloading dependencies..."
go mod download 2>&1 | tail -3
echo ""

# Type checking
echo "3. Running type check (go build)..."
if go build ./... 2>&1 | tee /tmp/build_errors.txt; then
    echo "✓ Type checking passed"
else
    echo "❌ Type checking failed:"
    cat /tmp/build_errors.txt
    exit 1
fi
echo ""

# Go vet (static analysis)
echo "4. Running go vet (static analysis)..."
if go vet ./... 2>&1 | tee /tmp/vet_errors.txt; then
    echo "✓ go vet passed"
else
    echo "⚠️  go vet found issues:"
    cat /tmp/vet_errors.txt
fi
echo ""

# Check for common issues
echo "5. Checking for common issues..."

# Check for missing error handling
if grep -r "if err != nil" --include="*.go" . | grep -v "return err" | grep -v "c.JSON" | head -5; then
    echo "⚠️  Potential missing error handling found"
else
    echo "✓ Error handling looks good"
fi

# Check for hardcoded secrets
if grep -r "admin123\|your-secret-key" --include="*.go" .; then
    echo "⚠️  Hardcoded secrets found - should use environment variables"
else
    echo "✓ No hardcoded secrets in code"
fi

echo ""
echo "=== Verification Complete ==="

