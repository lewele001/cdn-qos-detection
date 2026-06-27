# CDN Quality Monitor - Deployment Guide

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- For local development: Go 1.21+

## Quick Start with Docker

1. **Clone and configure**:
```bash
cd /data/yiqing.zhao/qms
cp config/cdn_nodes.yaml config/cdn_nodes.local.yaml
# Edit config/cdn_nodes.local.yaml with your CDN nodes
```

2. **Start all services**:
```bash
docker-compose up -d
```

3. **Access dashboards**:
- Grafana: http://localhost:3000 (admin/admin)
- Prometheus: http://localhost:9090
- Probe metrics: http://localhost:8080/metrics
- Status API: http://localhost:8080/status

4. **Test DNS resolution** (from another machine):
```bash
dig @<your-server-ip> cdn.example.com
```

## Service Architecture

```
┌──────────────┐
│ Probe Service│ :8080
│  - HTTP checks
│  - TCP probes
│  - Download tests
│  - DNS checks
└──────┬───────┘
       │ metrics
       ▼
┌──────────────┐     ┌──────────────────┐
│  Prometheus  │────>│ VictoriaMetrics  │
│    :9090     │     │      :8428       │
└──────┬───────┘     └─────────┬────────┘
       │                       │
       └───────────┬───────────┘
                   ▼
           ┌──────────────┐
           │   Grafana    │ :3000
           └──────────────┘

┌──────────────┐
│  DNS Server  │ :53/udp
│ (Smart routing)
└──────────────┘
```

## Local Development

### Build and run probe service:
```bash
make deps
make dev-probe
```

### Build and run DNS service (requires root):
```bash
sudo make dev-dns
```

### Run tests:
```bash
make test
```

## Configuration

### Adding CDN Nodes

Edit `config/cdn_nodes.yaml`:

```yaml
cdn_providers:
  - name: my-cdn
    nodes:
      - name: my-cdn-node-1
        endpoint: https://cdn.mycompany.com
        ip: 203.0.113.10
        region: us-west
        test_file_url: https://cdn.mycompany.com/test/1mb.bin
        dns_servers: ["8.8.8.8"]
        weight: 100
        enabled: true
```

### Tuning Probe Intervals

```yaml
probe_config:
  interval_seconds: 30      # Adjust based on your needs
  timeout_seconds: 10       # Network timeout
  concurrent_probes: 10     # Parallel probe limit
```

### DNS Configuration

```yaml
dns_config:
  listen_addr: ":53"
  domain: "cdn.example.com"       # Your domain
  default_ttl: 60                 # DNS TTL in seconds
  min_quality_score: 50.0         # Minimum score for routing
```

## Production Deployment

### Recommended Setup

1. **Multiple Probe Instances**: Deploy probes in different regions for accurate latency measurement

2. **Centralized Metrics**: Use remote_write to send all metrics to VictoriaMetrics

3. **DNS HA**: Run multiple DNS servers with anycast for high availability

4. **Security**:
   - Use firewall rules to restrict DNS port 53
   - Enable authentication for Prometheus/Grafana
   - Use HTTPS for web interfaces

### Example Production docker-compose Override

Create `docker-compose.prod.yml`:

```yaml
version: '3.8'

services:
  probe:
    environment:
      - CONFIG_PATH=/app/config/cdn_nodes.prod.yaml
    deploy:
      replicas: 2

  dns:
    deploy:
      replicas: 3

  grafana:
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD}
      - GF_SERVER_ROOT_URL=https://grafana.example.com
```

Run with:
```bash
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

## Monitoring

### Key Metrics to Watch

1. **cdn_quality_score** - Overall health of each CDN node
2. **cdn_http_availability** - Uptime of CDN endpoints
3. **cdn_http_latency_ms** - Response times
4. **cdn_download_bandwidth_mbps** - Throughput performance

### Alerting Rules

Add to Prometheus `prometheus.yml`:

```yaml
rule_files:
  - /etc/prometheus/alerts.yml

alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

Create `alerts.yml`:

```yaml
groups:
  - name: cdn_alerts
    rules:
      - alert: CDNNodeDown
        expr: cdn_http_availability == 0
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "CDN node {{ $labels.node }} is down"

      - alert: CDNHighLatency
        expr: cdn_http_latency_ms > 500
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "High latency on {{ $labels.node }}"
```

## Troubleshooting

### Probes Not Running

Check logs:
```bash
docker-compose logs probe
```

Verify config:
```bash
docker-compose exec probe cat /app/config/cdn_nodes.yaml
```

### DNS Not Resolving

Test DNS server directly:
```bash
dig @localhost cdn.example.com
```

Check if port 53 is accessible:
```bash
netstat -tulpn | grep :53
```

### Metrics Not Appearing

Verify Prometheus scraping:
```bash
curl http://localhost:8080/metrics
curl http://localhost:9090/api/v1/targets
```

## Scaling

### Horizontal Scaling

Run multiple probe instances across regions:

```yaml
# Probe in US
probe-us:
  build: .
  environment:
    - REGION=us-east

# Probe in EU
probe-eu:
  build: .
  environment:
    - REGION=eu-west
```

### Data Retention

VictoriaMetrics retention (default 12 weeks):

```yaml
victoriametrics:
  command:
    - '--retentionPeriod=52w'  # 1 year
```

## Backup and Recovery

### Backup Grafana Dashboards

```bash
docker-compose exec grafana grafana-cli admin export-dashboard > backup.json
```

### Backup Metrics Data

```bash
docker-compose exec victoriametrics cp -r /victoria-metrics-data /backup/
```
