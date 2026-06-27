# API Documentation

## HTTP Endpoints

### Probe Service (Port 8080)

#### GET /metrics
Prometheus metrics endpoint.

**Response**: Prometheus text format

**Metrics**:
- `cdn_http_latency_ms{node, provider, region}` - HTTP response latency
- `cdn_tcp_latency_ms{node, provider, region}` - TCP connection latency
- `cdn_dns_latency_ms{node, provider, region}` - DNS resolution latency
- `cdn_download_bandwidth_mbps{node, provider, region}` - Download bandwidth
- `cdn_http_availability{node, provider, region}` - HTTP availability (0/1)
- `cdn_tcp_availability{node, provider, region}` - TCP availability (0/1)
- `cdn_dns_availability{node, provider, region}` - DNS availability (0/1)
- `cdn_quality_score{node, provider, region}` - Overall quality score (0-100)

#### GET /health
Health check endpoint.

**Response**: 200 OK with body "OK"

#### GET /status
Current quality scores for all nodes.

**Response**: JSON array
```json
[
  {
    "node": "cf-global-1",
    "score": 95.3
  },
  {
    "node": "akamai-us-1",
    "score": 87.6
  }
]
```

## DNS Service (Port 53 UDP)

The DNS service responds to A record queries for the configured domain.

**Query**: `cdn.example.com` (or configured domain)
**Response**: IP address of the highest-scoring CDN node

The service performs intelligent routing based on:
1. Real-time quality scores from probe data
2. Minimum quality threshold (configurable)
3. Client geographic location (future enhancement)

## Configuration

### cdn_nodes.yaml Structure

```yaml
cdn_providers:
  - name: provider-name
    nodes:
      - name: node-identifier
        endpoint: https://cdn.example.com
        ip: 1.2.3.4
        region: us-east
        test_file_url: https://cdn.example.com/test.bin
        dns_servers:
          - 8.8.8.8
        weight: 100
        enabled: true

probe_config:
  interval_seconds: 30        # Probe interval
  timeout_seconds: 10         # Probe timeout
  test_file_size_mb: 1.0     # Download test file size
  concurrent_probes: 10       # Max concurrent probes
  http_check_enabled: true
  tcp_check_enabled: true
  download_test_enabled: true
  dns_check_enabled: true

dns_config:
  listen_addr: ":53"
  domain: "cdn.example.com"
  default_ttl: 60
  geoip_db_path: "/path/to/GeoIP.mmdb"
  min_quality_score: 50.0
```

## Quality Scoring Algorithm

The system calculates a 0-100 quality score based on weighted metrics:

| Metric | Weight | Excellent | Good | Poor |
|--------|--------|-----------|------|------|
| HTTP Latency | 25% | ≤50ms | ≤150ms | ≤500ms |
| TCP Latency | 15% | ≤50ms | ≤150ms | ≤500ms |
| DNS Latency | 10% | ≤50ms | ≤150ms | ≤500ms |
| Bandwidth | 30% | ≥100Mbps | ≥50Mbps | ≥10Mbps |
| Availability | 20% | HTTP(50%) + TCP(30%) + DNS(20%) |

**Overall Score** = Σ(metric_score × weight)

Nodes below the minimum quality score are excluded from DNS routing.
