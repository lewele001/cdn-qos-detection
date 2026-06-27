#!/bin/bash

# CDN Monitor - Performance Benchmark

set -e

echo "CDN Quality Monitor - Performance Benchmark"
echo "==========================================="
echo ""

# Check if services are running
if ! docker-compose ps | grep -q "Up"; then
    echo "Error: Services are not running. Start with:"
    echo "  docker-compose up -d"
    exit 1
fi

PROBE_URL="http://localhost:8080"
ITERATIONS=100
CONCURRENT=10

echo "Configuration:"
echo "  Target: $PROBE_URL"
echo "  Iterations: $ITERATIONS"
echo "  Concurrent requests: $CONCURRENT"
echo ""

# Check if hey is installed
if ! command -v hey &> /dev/null; then
    echo "Installing 'hey' benchmark tool..."
    go install github.com/rakyll/hey@latest
fi

echo "Running benchmarks..."
echo ""

# Benchmark /health endpoint
echo "1. Health Endpoint Benchmark"
echo "   GET $PROBE_URL/health"
hey -n $ITERATIONS -c $CONCURRENT $PROBE_URL/health
echo ""

# Benchmark /metrics endpoint
echo "2. Metrics Endpoint Benchmark"
echo "   GET $PROBE_URL/metrics"
hey -n $ITERATIONS -c $CONCURRENT $PROBE_URL/metrics
echo ""

# Benchmark /status endpoint
echo "3. Status API Benchmark"
echo "   GET $PROBE_URL/status"
hey -n $ITERATIONS -c $CONCURRENT $PROBE_URL/status
echo ""

# Memory and CPU usage
echo "4. Resource Usage"
echo ""
docker stats --no-stream --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}"
echo ""

# Probe latency stats
echo "5. Probe Latency Statistics (from last 5 minutes)"
echo ""
curl -s "http://localhost:9090/api/v1/query?query=histogram_quantile(0.95,%20rate(cdn_http_latency_ms[5m]))" | \
  jq -r '.data.result[] | "\(.metric.node): \(.value[1])ms (p95)"'
echo ""

# Quality scores
echo "6. Current Quality Scores"
echo ""
curl -s $PROBE_URL/status | jq -r '.[] | "\(.node): \(.score)"'
echo ""

echo "Benchmark complete!"
