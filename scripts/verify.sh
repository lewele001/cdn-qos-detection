#!/bin/bash

set -e

echo "=================================="
echo "CDN Quality Monitor - Verification"
echo "=================================="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if services are running
echo "1. Checking Docker services..."
if docker-compose ps | grep -q "Up"; then
    echo -e "${GREEN}✓ Docker services are running${NC}"
else
    echo -e "${RED}✗ Docker services are not running${NC}"
    echo "  Run: docker-compose up -d"
    exit 1
fi
echo ""

# Check probe service health
echo "2. Checking Probe service..."
if curl -s http://localhost:8080/health | grep -q "OK"; then
    echo -e "${GREEN}✓ Probe service is healthy${NC}"
else
    echo -e "${RED}✗ Probe service is not responding${NC}"
fi

# Check if metrics are being exported
if curl -s http://localhost:8080/metrics | grep -q "cdn_"; then
    echo -e "${GREEN}✓ Metrics are being exported${NC}"

    # Count metrics
    metric_count=$(curl -s http://localhost:8080/metrics | grep "^cdn_" | wc -l)
    echo "  Found $metric_count CDN metrics"
else
    echo -e "${YELLOW}⚠ No CDN metrics found yet (may need more time)${NC}"
fi
echo ""

# Check status API
echo "3. Checking Status API..."
status_response=$(curl -s http://localhost:8080/status)
if echo "$status_response" | grep -q "node"; then
    echo -e "${GREEN}✓ Status API is working${NC}"
    node_count=$(echo "$status_response" | grep -o '"node"' | wc -l)
    echo "  Monitoring $node_count nodes"
else
    echo -e "${YELLOW}⚠ Status API returned no data yet${NC}"
fi
echo ""

# Check Prometheus
echo "4. Checking Prometheus..."
if curl -s http://localhost:9090/-/healthy | grep -q "Healthy"; then
    echo -e "${GREEN}✓ Prometheus is healthy${NC}"

    # Check if Prometheus is scraping
    targets=$(curl -s http://localhost:9090/api/v1/targets | grep -o '"health":"up"' | wc -l)
    echo "  Active targets: $targets"
else
    echo -e "${RED}✗ Prometheus is not responding${NC}"
fi
echo ""

# Check VictoriaMetrics
echo "5. Checking VictoriaMetrics..."
if curl -s http://localhost:8428/health > /dev/null 2>&1; then
    echo -e "${GREEN}✓ VictoriaMetrics is healthy${NC}"
else
    echo -e "${RED}✗ VictoriaMetrics is not responding${NC}"
fi
echo ""

# Check Grafana
echo "6. Checking Grafana..."
if curl -s http://localhost:3000/api/health | grep -q "ok"; then
    echo -e "${GREEN}✓ Grafana is healthy${NC}"
else
    echo -e "${RED}✗ Grafana is not responding${NC}"
fi
echo ""

# Check DNS service
echo "7. Checking DNS service..."
if docker-compose ps dns | grep -q "Up"; then
    echo -e "${GREEN}✓ DNS service is running${NC}"

    # Try DNS query (requires dig)
    if command -v dig > /dev/null 2>&1; then
        if dig @localhost cdn.example.com +short +timeout=2 > /dev/null 2>&1; then
            echo -e "${GREEN}✓ DNS resolution is working${NC}"
        else
            echo -e "${YELLOW}⚠ DNS query failed (may need to configure domain)${NC}"
        fi
    else
        echo "  (install 'dig' to test DNS resolution)"
    fi
else
    echo -e "${RED}✗ DNS service is not running${NC}"
fi
echo ""

# Summary
echo "=================================="
echo "Verification Summary"
echo "=================================="
echo ""
echo "Quick links:"
echo "  • Grafana: http://localhost:3000 (admin/admin)"
echo "  • Prometheus: http://localhost:9090"
echo "  • Metrics: http://localhost:8080/metrics"
echo "  • Status: http://localhost:8080/status"
echo ""
echo "To view real-time logs:"
echo "  docker-compose logs -f probe"
echo ""
echo "To test a specific CDN node manually:"
echo "  curl -w '@-' http://localhost:8080/status | jq"
echo ""
