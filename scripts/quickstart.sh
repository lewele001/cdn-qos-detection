#!/bin/bash

set -e

echo "=================================="
echo "CDN Quality Monitor - Quick Start"
echo "=================================="
echo ""

# Check prerequisites
command -v docker >/dev/null 2>&1 || { echo "Error: docker is required but not installed. Aborting." >&2; exit 1; }
command -v docker-compose >/dev/null 2>&1 || { echo "Error: docker-compose is required but not installed. Aborting." >&2; exit 1; }

echo "✓ Prerequisites check passed"
echo ""

# Build containers
echo "Building Docker images..."
docker-compose build
echo "✓ Build completed"
echo ""

# Start services
echo "Starting services..."
docker-compose up -d
echo "✓ Services started"
echo ""

# Wait for services to be ready
echo "Waiting for services to be ready..."
sleep 10

# Check health
echo "Checking service health..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✓ Probe service is healthy"
else
    echo "⚠ Warning: Probe service may not be ready yet"
fi

if curl -s http://localhost:9090/-/healthy > /dev/null; then
    echo "✓ Prometheus is healthy"
else
    echo "⚠ Warning: Prometheus may not be ready yet"
fi

echo ""
echo "=================================="
echo "Deployment Complete!"
echo "=================================="
echo ""
echo "Access the following services:"
echo ""
echo "  Grafana Dashboard: http://localhost:3000"
echo "    Username: admin"
echo "    Password: admin"
echo ""
echo "  Prometheus: http://localhost:9090"
echo "  Probe Metrics: http://localhost:8080/metrics"
echo "  Status API: http://localhost:8080/status"
echo ""
echo "To view logs:"
echo "  docker-compose logs -f"
echo ""
echo "To stop services:"
echo "  docker-compose down"
echo ""
echo "For more information, see docs/DEPLOYMENT.md"
echo ""
