# CDN Quality Monitor - Architecture

## System Overview

The CDN Quality Monitor is a distributed system designed to continuously evaluate the quality of multiple CDN providers and intelligently route traffic to the best-performing nodes.

## Components

### 1. Probe Service
**Purpose**: Continuously monitor CDN node health and performance

**Responsibilities**:
- Execute periodic probes against all configured CDN nodes
- Measure HTTP latency, TCP latency, DNS resolution time
- Perform bandwidth tests via file downloads
- Export metrics to Prometheus

**Technology**: Go, Prometheus client

**Scaling**: Can run multiple instances in different geographic regions for accurate latency measurements

### 2. Scoring Engine
**Purpose**: Calculate quality scores from probe results

**Algorithm**:
```
Overall Score = (HTTP_latency × 0.25) + 
                (TCP_latency × 0.15) + 
                (DNS_latency × 0.10) + 
                (Bandwidth × 0.30) + 
                (Availability × 0.20)
```

**Normalization**:
- Latency: 0-50ms = 100 points, exponential decay beyond
- Bandwidth: Linear scale from 0-100+ Mbps
- Availability: Boolean checks (HTTP 50%, TCP 30%, DNS 20%)

### 3. DNS Service
**Purpose**: Provide intelligent DNS resolution based on quality scores

**Features**:
- Standard DNS server listening on port 53/UDP
- Returns IP of highest-scoring CDN node
- Minimum quality threshold filtering
- Future: GeoIP-based routing

**Technology**: Go, miekg/dns library

### 4. Metrics Storage
**Purpose**: Store time-series metrics for analysis and alerting

**Components**:
- **Prometheus**: Short-term metrics collection and alerting
- **VictoriaMetrics**: Long-term storage and high-performance queries
- **Grafana**: Visualization and dashboards

**Data Flow**:
```
Probe → Prometheus → VictoriaMetrics → Grafana
              ↓
         Alertmanager
```

## Data Flow

```
┌────────────────────────────────────────────────────┐
│ Probe Cycle (every 30s)                            │
├────────────────────────────────────────────────────┤
│                                                    │
│  1. Fetch enabled CDN nodes from config           │
│                                                    │
│  2. Execute probes concurrently:                  │
│     ├─ HTTP GET request (measure latency)        │
│     ├─ TCP connection test (measure handshake)   │
│     ├─ DNS resolution (measure lookup time)      │
│     └─ Download test file (measure bandwidth)    │
│                                                    │
│  3. Collect results                               │
│                                                    │
│  4. Calculate quality scores                      │
│                                                    │
│  5. Export to Prometheus metrics                  │
│                                                    │
└────────────────────────────────────────────────────┘
          │
          ▼
┌────────────────────────────────────────────────────┐
│ DNS Resolution (per query)                         │
├────────────────────────────────────────────────────┤
│                                                    │
│  1. Receive DNS query for cdn.example.com         │
│                                                    │
│  2. Extract client IP for geo routing             │
│                                                    │
│  3. Fetch current quality scores                  │
│                                                    │
│  4. Filter nodes:                                 │
│     ├─ Score >= minimum threshold                │
│     └─ Regional preference (future)              │
│                                                    │
│  5. Select highest-scoring node                   │
│                                                    │
│  6. Return node IP as DNS A record                │
│                                                    │
└────────────────────────────────────────────────────┘
```

## Deployment Topologies

### Single Region Deployment
```
┌─────────────────────┐
│  Docker Host        │
│  ┌───────────────┐  │
│  │ Probe Service │  │
│  └───────┬───────┘  │
│          │          │
│  ┌───────▼───────┐  │
│  │  Prometheus   │  │
│  └───────┬───────┘  │
│          │          │
│  ┌───────▼───────┐  │
│  │ VictoriaMetrics│ │
│  └───────┬───────┘  │
│          │          │
│  ┌───────▼───────┐  │
│  │   Grafana     │  │
│  └───────────────┘  │
│                     │
│  ┌───────────────┐  │
│  │  DNS Service  │  │
│  └───────────────┘  │
└─────────────────────┘
```

### Multi-Region Deployment
```
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│  US-East     │      │  EU-West     │      │  APAC        │
│  ┌────────┐  │      │  ┌────────┐  │      │  ┌────────┐  │
│  │ Probe  │  │      │  │ Probe  │  │      │  │ Probe  │  │
│  └────┬───┘  │      │  └────┬───┘  │      │  └────┬───┘  │
└───────┼──────┘      └───────┼──────┘      └───────┼──────┘
        │                     │                     │
        └─────────────────────┴─────────────────────┘
                              │
                    ┌─────────▼──────────┐
                    │ Central Prometheus │
                    │   + VictoriaMetrics│
                    └─────────┬──────────┘
                              │
                    ┌─────────▼──────────┐
                    │     Grafana        │
                    └────────────────────┘

┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│ DNS (Anycast)│      │ DNS (Anycast)│      │ DNS (Anycast)│
│  US-East     │      │  EU-West     │      │  APAC        │
└──────────────┘      └──────────────┘      └──────────────┘
```

## Key Design Decisions

### 1. Pull vs Push Metrics
**Decision**: Pull-based (Prometheus)
**Rationale**: 
- Service discovery
- Easier debugging (scrape endpoint always available)
- Standard cloud-native pattern

### 2. Scoring Algorithm
**Decision**: Weighted multi-dimensional scoring
**Rationale**:
- Bandwidth most important (30%) - affects user experience
- Availability critical (20%) - can't route to down nodes
- Latency matters (25% HTTP + 15% TCP + 10% DNS)
- Easy to tune weights based on workload

### 3. DNS vs HTTP Redirect
**Decision**: DNS-based routing
**Rationale**:
- Lower latency (one resolution vs multiple redirects)
- CDN-native approach
- Better caching behavior
- Transparent to clients

### 4. Concurrent Probing
**Decision**: Configurable concurrency limit (default 10)
**Rationale**:
- Balance between speed and resource usage
- Prevent thundering herd
- Allows customization based on deployment size

## Security Considerations

1. **DNS Amplification Protection**: Rate limiting on DNS queries
2. **Metrics Authentication**: Prometheus basic auth in production
3. **Config Validation**: YAML schema validation on startup
4. **Network Isolation**: Docker networks for service communication
5. **Least Privilege**: Non-root containers where possible

## Performance Characteristics

- **Probe Latency**: ~500ms per node (parallelized)
- **DNS Response**: <10ms (in-memory score lookup)
- **Metrics Export**: ~1-2MB per 1000 nodes per scrape
- **Memory Usage**: ~50MB base + 1MB per 100 nodes
- **CPU Usage**: <5% during steady-state probing

## Future Enhancements

1. **GeoIP Integration**: Route based on client location
2. **Machine Learning**: Predict failures before they occur
3. **Custom Probes**: Pluggable probe implementations
4. **Multi-Protocol**: Support for protocols beyond HTTP/TCP
5. **API Gateway**: RESTful API for score queries
6. **Webhook Alerts**: Immediate notification of quality degradation
7. **Historical Analysis**: Trending and capacity planning
