#!/bin/bash

set -e

echo "========================================="
echo "CDN Quality Monitor - Production Deployment"
echo "========================================="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check prerequisites
echo -e "${BLUE}Checking prerequisites...${NC}"

command -v docker >/dev/null 2>&1 || { echo -e "${RED}Error: docker is required${NC}" >&2; exit 1; }
command -v docker-compose >/dev/null 2>&1 || { echo -e "${RED}Error: docker-compose is required${NC}" >&2; exit 1; }

echo -e "${GREEN}✓ Prerequisites check passed${NC}"
echo ""

# Check if .env file exists
if [ ! -f .env ]; then
    echo -e "${YELLOW}Warning: .env file not found${NC}"
    echo "Creating .env from .env.example..."
    cp .env.example .env
    echo ""
    echo -e "${RED}IMPORTANT: Please edit .env file and set strong passwords!${NC}"
    echo "  - API_PASSWORD"
    echo "  - GRAFANA_PASSWORD"
    echo "  - REDIS_PASSWORD (if using Redis)"
    echo ""
    read -p "Press Enter after editing .env file..."
fi

# Load environment variables
source .env

# Validate critical settings
echo -e "${BLUE}Validating configuration...${NC}"

if [ "$API_PASSWORD" == "changeme_strong_password_here" ]; then
    echo -e "${RED}Error: Please change API_PASSWORD in .env file${NC}"
    exit 1
fi

if [ "$GRAFANA_PASSWORD" == "changeme_strong_password_here" ]; then
    echo -e "${RED}Error: Please change GRAFANA_PASSWORD in .env file${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Configuration validation passed${NC}"
echo ""

# Build images
echo -e "${BLUE}Building Docker images...${NC}"
export BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
export GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

docker-compose -f docker-compose.prod.yml build --no-cache

echo -e "${GREEN}✓ Build completed${NC}"
echo ""

# Create data directories
echo -e "${BLUE}Creating data directories...${NC}"
mkdir -p data/prometheus data/victoriametrics data/grafana

echo -e "${GREEN}✓ Data directories created${NC}"
echo ""

# Pull official images
echo -e "${BLUE}Pulling official images...${NC}"
docker-compose -f docker-compose.prod.yml pull prometheus victoriametrics grafana alertmanager

echo -e "${GREEN}✓ Images pulled${NC}"
echo ""

# Start services
echo -e "${BLUE}Starting services...${NC}"
docker-compose -f docker-compose.prod.yml up -d

echo -e "${GREEN}✓ Services started${NC}"
echo ""

# Wait for services to be ready
echo -e "${BLUE}Waiting for services to be ready...${NC}"
sleep 15

# Health checks
echo -e "${BLUE}Performing health checks...${NC}"

check_health() {
    local service=$1
    local url=$2
    local max_attempts=30
    local attempt=1

    while [ $attempt -le $max_attempts ]; do
        if curl -sf "$url" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ $service is healthy${NC}"
            return 0
        fi
        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done

    echo -e "${RED}✗ $service health check failed${NC}"
    return 1
}

check_health "Probe service" "http://localhost:${PROBE_PORT:-8080}/health"
check_health "Prometheus" "http://localhost:${PROMETHEUS_PORT:-9090}/-/healthy"
check_health "VictoriaMetrics" "http://localhost:${VICTORIA_PORT:-8428}/health"
check_health "Grafana" "http://localhost:${GRAFANA_PORT:-3000}/api/health"

echo ""

# Display summary
echo "========================================="
echo -e "${GREEN}Deployment Complete!${NC}"
echo "========================================="
echo ""
echo "Services:"
echo "  • Probe Service:       http://localhost:${PROBE_PORT:-8080}"
echo "  • Grafana:             http://localhost:${GRAFANA_PORT:-3000}"
echo "    Username: ${GRAFANA_USER:-admin}"
echo "    Password: ${GRAFANA_PASSWORD}"
echo "  • Prometheus:          http://localhost:${PROMETHEUS_PORT:-9090}"
echo "  • VictoriaMetrics:     http://localhost:${VICTORIA_PORT:-8428}"
echo "  • Alertmanager:        http://localhost:${ALERTMANAGER_PORT:-9093}"
echo ""
echo "Health Endpoints:"
echo "  • Health Check:        http://localhost:${PROBE_PORT:-8080}/health"
echo "  • Readiness Check:     http://localhost:${PROBE_PORT:-8080}/ready"
echo "  • Metrics:             http://localhost:${PROBE_PORT:-8080}/metrics"
echo "  • Status API:          http://localhost:${PROBE_PORT:-8080}/status"
echo ""
echo "Useful Commands:"
echo "  • View logs:           docker-compose -f docker-compose.prod.yml logs -f"
echo "  • View probe logs:     docker-compose -f docker-compose.prod.yml logs -f probe"
echo "  • Restart services:    docker-compose -f docker-compose.prod.yml restart"
echo "  • Stop services:       docker-compose -f docker-compose.prod.yml down"
echo "  • Update config:       vim config/cdn_nodes.yaml && docker-compose -f docker-compose.prod.yml restart probe dns"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "  1. Configure your CDN nodes in config/cdn_nodes.yaml"
echo "  2. Access Grafana and review dashboards"
echo "  3. Configure alerting in deployment/alertmanager.yml"
echo "  4. Set up backups for data volumes"
echo "  5. Configure firewall rules"
echo ""
