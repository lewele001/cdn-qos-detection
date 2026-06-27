# CDN Quality Monitor - 完整技术文档

## 目录

1. [系统架构](#系统架构)
2. [功能模块详细设计](#功能模块详细设计)
3. [接口文档](#接口文档)
4. [编译指南](#编译指南)
5. [部署教程](#部署教程)

---

# 系统架构

## 总体架构图

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           CDN Quality Monitor                             │
│                          实时质量探测与智能调度                            │
└─────────────────────────────────────────────────────────────────────────┘

┌──────────────┐
│   终端用户    │
└──────┬───────┘
       │ 1. DNS Query: cdn.example.com
       │
       ▼
┌──────────────────────────────────────────────────────────────┐
│                     DNS调度服务 (Port 53/UDP)                 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  DNS Server (miekg/dns)                              │   │
│  │  - 接收DNS查询请求                                     │   │
│  │  - 获取实时质量分数                                     │   │
│  │  - 返回最优CDN节点IP                                   │   │
│  └────────────────┬─────────────────────────────────────┘   │
└───────────────────┼─────────────────────────────────────────┘
                    │ 2. 查询质量分数
                    ▼
┌──────────────────────────────────────────────────────────────┐
│                    评分引擎 (Scorer)                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Quality Scorer                                      │   │
│  │  - 存储各节点质量分数                                  │   │
│  │  - 提供最优节点查询                                    │   │
│  │  - 支持区域路由                                        │   │
│  └────────────────▲─────────────────────────────────────┘   │
└───────────────────┼─────────────────────────────────────────┘
                    │ 3. 计算并更新分数
                    │
┌──────────────────────────────────────────────────────────────┐
│                 探测服务 (Port 8080/HTTP)                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Probe Engine                                        │   │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐    │   │
│  │  │HTTP探测    │  │TCP探测     │  │DNS探测     │    │   │
│  │  │- 延迟      │  │- 连接时间  │  │- 解析时间  │    │   │
│  │  │- 可用性    │  │- 握手延迟  │  │- 可用性    │    │   │
│  │  └────────────┘  └────────────┘  └────────────┘    │   │
│  │  ┌────────────┐                                      │   │
│  │  │带宽测速    │                                      │   │
│  │  │- 下载测试  │                                      │   │
│  │  │- 计算带宽  │                                      │   │
│  │  └────────────┘                                      │   │
│  └────────────────┬─────────────────────────────────────┘   │
│                   │ 4. 探测结果                              │
│  ┌────────────────▼─────────────────────────────────────┐   │
│  │  Metrics Exporter (Prometheus)                       │   │
│  │  - cdn_http_latency_ms                               │   │
│  │  - cdn_tcp_latency_ms                                │   │
│  │  - cdn_dns_latency_ms                                │   │
│  │  - cdn_download_bandwidth_mbps                       │   │
│  │  - cdn_quality_score                                 │   │
│  └──────────────────────────────────────────────────────┘   │
└───────────────────┬─────────────────────────────────────────┘
                    │ 5. 指标抓取 (HTTP GET /metrics)
                    ▼
┌──────────────────────────────────────────────────────────────┐
│                    监控数据层                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐       │
│  │ Prometheus   │─>│VictoriaMetrics│<─│ Grafana     │       │
│  │ (抓取&短期)  │  │ (长期存储)    │  │ (可视化)     │       │
│  └──────────────┘  └──────────────┘  └──────────────┘       │
│                           │                                   │
│                           │ 6. 告警触发                       │
│                           ▼                                   │
│                    ┌──────────────┐                          │
│                    │ Alertmanager │                          │
│                    │ (告警管理)    │                          │
│                    └──────┬───────┘                          │
└───────────────────────────┼─────────────────────────────────┘
                            │ 7. 通知
                            ▼
                   ┌─────────────────┐
                   │  Email / Slack  │
                   │  运维团队        │
                   └─────────────────┘

┌──────────────────────────────────────────────────────────────┐
│                      被探测的CDN节点                           │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐    │
│  │CloudFlare│  │  Akamai  │  │  阿里云  │  │  腾讯云  │    │
│  │ (Global) │  │(US-East) │  │(CN-HZ)   │  │(CN-GZ)   │    │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘    │
└──────────────────────────────────────────────────────────────┘
```

## 数据流向图

```
┌──────────┐
│配置文件   │ cdn_nodes.yaml
└────┬─────┘
     │ 启动时加载
     ▼
┌─────────────────────────────────────────────────────────┐
│                  Probe Engine                            │
│                                                          │
│  每30秒执行探测循环:                                      │
│  ┌────────────────────────────────────────────────┐    │
│  │ for each CDN node:                             │    │
│  │   1. HTTP GET -> latency, availability         │    │
│  │   2. TCP Dial -> connection time               │    │
│  │   3. DNS Lookup -> resolution time             │    │
│  │   4. Download Test -> bandwidth                │    │
│  │   5. Create ProbeResult{...}                   │    │
│  │   6. Send to resultsChan                       │    │
│  └────────────────────────────────────────────────┘    │
└─────────────────┬───────────────────────────────────────┘
                  │
                  │ ProbeResult
                  ▼
┌─────────────────────────────────────────────────────────┐
│              Main Processing Loop                        │
│                                                          │
│  for result := range resultsChan {                      │
│    ┌──────────────────────────────────────┐            │
│    │ 1. scorer.CalculateScore(result)     │            │
│    │    - HTTPLatency -> score (0-100)    │            │
│    │    - TCPLatency -> score (0-100)     │            │
│    │    - DNSLatency -> score (0-100)     │            │
│    │    - Bandwidth -> score (0-100)      │            │
│    │    - Availability -> score (0-100)   │            │
│    │    - Overall = weighted sum          │            │
│    └──────────────────────────────────────┘            │
│    ┌──────────────────────────────────────┐            │
│    │ 2. metrics.RecordProbe(...)          │            │
│    │    - Update Prometheus metrics       │            │
│    └──────────────────────────────────────┘            │
│    ┌──────────────────────────────────────┐            │
│    │ 3. metrics.RecordQualityScore(...)   │            │
│    │    - Update quality score gauge      │            │
│    └──────────────────────────────────────┘            │
│  }                                                       │
└─────────────────────────────────────────────────────────┘
                  │
                  │ Metrics exposed
                  ▼
┌─────────────────────────────────────────────────────────┐
│            HTTP Server :8080                             │
│  GET /metrics   -> Prometheus format                    │
│  GET /health    -> {"status":"ok"}                      │
│  GET /ready     -> {"status":"ready","nodes":5}         │
│  GET /status    -> [{node,score}...]                    │
│  GET /nodes     -> [{name,ip,region}...]               │
└─────────────────┬───────────────────────────────────────┘
                  │
                  │ HTTP GET /metrics (every 15s)
                  ▼
┌─────────────────────────────────────────────────────────┐
│                  Prometheus                              │
│  - Scrape metrics                                        │
│  - Evaluate alert rules                                 │
│  - Remote write to VictoriaMetrics                      │
└─────────────────────────────────────────────────────────┘
```

## DNS查询流程图

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ dig cdn.example.com
     ▼
┌─────────────────────────────────────────────────────────┐
│              DNS Server :53/UDP                          │
│                                                          │
│  handleDNSRequest(w, r):                                │
│    1. Parse DNS question                                │
│       ├─ qtype != A ? -> return                         │
│       └─ qname != configured domain? -> return          │
│                                                          │
│    2. Extract client IP                                 │
│       clientIP = w.RemoteAddr()                         │
│                                                          │
│    3. Get best node                                     │
│       bestNode = getBestNode(clientIP)                  │
│       ├─ Get all scores from scorer                     │
│       ├─ Filter by min quality score (50.0)            │
│       ├─ Sort by overall score (desc)                   │
│       └─ Return top node                                │
│                                                          │
│    4. Lookup node IP                                    │
│       ip = nodeIPs[bestNode.NodeName]                   │
│                                                          │
│    5. Build DNS response                                │
│       A record: cdn.example.com -> ip                   │
│       TTL: 60 seconds                                   │
│                                                          │
│    6. Send response                                     │
│       w.WriteMsg(response)                              │
└─────────────────────────────────────────────────────────┘
     │
     │ DNS Response: A 1.1.1.1 (TTL=60)
     ▼
┌──────────┐
│  Client  │ -> Connects to 1.1.1.1
└──────────┘
```

## 评分算法流程图

```
┌──────────────────────────────────────────────────────────┐
│           CalculateScore(ProbeResult)                     │
└──────────────────────────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
  ┌──────────┐  ┌──────────┐  ┌──────────┐
  │HTTP延迟  │  │TCP延迟   │  │DNS延迟   │
  │评分      │  │评分      │  │评分      │
  └────┬─────┘  └────┬─────┘  └────┬─────┘
       │             │             │
       │ scoreLatency(ms)          │
       │                           │
       │  ≤50ms    -> 100分        │
       │  ≤150ms   -> 100-70分     │
       │  ≤500ms   -> 70-30分      │
       │  >500ms   -> <30分        │
       │                           │
       └─────────────┬─────────────┘
                     │
        ┌────────────┼────────────┐
        │            │            │
        ▼            ▼            ▼
  ┌──────────┐  ┌──────────┐  ┌──────────┐
  │带宽评分  │  │可用性    │  │汇总      │
  └────┬─────┘  │评分      │  └────┬─────┘
       │         └────┬─────┘       │
       │              │             │
       │ scoreBandwidth(Mbps)       │
       │                            │
       │  ≥100Mbps -> 100分         │
       │  ≥50Mbps  -> 70-100分      │
       │  ≥10Mbps  -> 30-70分       │
       │  <10Mbps  -> 0-30分        │
       │                            │
       │ scoreAvailability()        │
       │  HTTP up  = 50分           │
       │  TCP up   = 30分           │
       │  DNS up   = 20分           │
       │                            │
       └────────────┬───────────────┘
                    │
                    ▼
        ┌───────────────────────┐
        │    Overall Score      │
        │  = HTTP × 0.25        │
        │  + TCP × 0.15         │
        │  + DNS × 0.10         │
        │  + Bandwidth × 0.30   │
        │  + Availability × 0.20│
        └───────────────────────┘
                    │
                    ▼
        ┌───────────────────────┐
        │  NodeScore {          │
        │    NodeName           │
        │    OverallScore       │
        │    各维度分数          │
        │    LastUpdated        │
        │  }                    │
        └───────────────────────┘
```

---

# 功能模块详细设计

## 1. 配置管理模块 (internal/config)

### 设计目标
- 统一管理CDN节点配置
- 支持YAML格式配置文件
- 提供配置验证和默认值

### 核心结构

```go
// Config 主配置结构
type Config struct {
    CDNProviders []CDNProvider  // CDN供应商列表
    ProbeConfig  ProbeConfig    // 探测配置
    DNSConfig    DNSConfig      // DNS配置
}

// CDNProvider CDN供应商
type CDNProvider struct {
    Name  string     // 供应商名称
    Nodes []CDNNode  // 节点列表
}

// CDNNode CDN节点
type CDNNode struct {
    Name           string   // 节点名称(唯一标识)
    Endpoint       string   // HTTP端点
    IP             string   // IP地址
    Region         string   // 地域
    TestFileURL    string   // 测速文件URL
    DNSServers     []string // DNS服务器
    Weight         int      // 权重
    Enabled        bool     // 是否启用
}

// ProbeConfig 探测配置
type ProbeConfig struct {
    IntervalSeconds     int     // 探测间隔(秒)
    TimeoutSeconds      int     // 超时时间(秒)
    TestFileSizeMB      float64 // 测试文件大小(MB)
    ConcurrentProbes    int     // 并发探测数
    HTTPCheckEnabled    bool    // HTTP检查开关
    TCPCheckEnabled     bool    // TCP检查开关
    DownloadTestEnabled bool    // 下载测试开关
    DNSCheckEnabled     bool    // DNS检查开关
}

// DNSConfig DNS配置
type DNSConfig struct {
    ListenAddr      string  // 监听地址
    Domain          string  // 管理的域名
    DefaultTTL      uint32  // 默认TTL
    GeoIPDBPath     string  // GeoIP数据库路径
    MinQualityScore float64 // 最低质量分数
}
```

### 关键方法

```go
// LoadConfig 从YAML文件加载配置
func LoadConfig(path string) (*Config, error)

// GetAllNodes 获取所有启用的节点
func (c *Config) GetAllNodes() []CDNNode
```

### 配置示例

```yaml
cdn_providers:
  - name: cloudflare
    nodes:
      - name: cf-global-1
        endpoint: https://cloudflare.com
        ip: 1.1.1.1
        region: global
        test_file_url: https://speed.cloudflare.com/__down?bytes=1000000
        dns_servers: ["1.1.1.1"]
        weight: 100
        enabled: true

probe_config:
  interval_seconds: 30
  timeout_seconds: 10
  test_file_size_mb: 1.0
  concurrent_probes: 10
  http_check_enabled: true
  tcp_check_enabled: true
  download_test_enabled: true
  dns_check_enabled: true

dns_config:
  listen_addr: ":53"
  domain: "cdn.example.com"
  default_ttl: 60
  min_quality_score: 50.0
```

---

## 2. 探测引擎模块 (internal/probe)

### 设计目标
- 周期性探测CDN节点质量
- 支持多种探测方式
- 并发控制和错误处理

### 核心结构

```go
// Prober 探测器
type Prober struct {
    httpClient     *http.Client // HTTP客户端(连接池)
    timeout        time.Duration // 超时时间
    testFileSizeMB float64      // 测试文件大小
}

// Result 探测结果
type Result struct {
    Node              CDNNode      // 节点信息
    Timestamp         time.Time    // 时间戳
    HTTPLatency       time.Duration // HTTP延迟
    TCPLatency        time.Duration // TCP延迟
    DNSLatency        time.Duration // DNS延迟
    DownloadBandwidth float64      // 下载带宽(Mbps)
    HTTPAvailable     bool         // HTTP可用性
    TCPAvailable      bool         // TCP可用性
    DNSAvailable      bool         // DNS可用性
    Error             error        // 错误信息
}

// Engine 探测引擎
type Engine struct {
    prober      *Prober          // 探测器
    config      *config.Config   // 配置
    resultsChan chan Result      // 结果通道
    stopChan    chan struct{}    // 停止信号
    wg          sync.WaitGroup   // 等待组
}
```

### 探测流程

```go
// ProbeAll 执行全部探测
func (p *Prober) ProbeAll(ctx context.Context, node CDNNode) Result {
    result := Result{
        Node:      node,
        Timestamp: time.Now(),
    }
    
    // 1. HTTP探测
    httpLatency, available := p.probeHTTP(ctx, node.Endpoint)
    result.HTTPLatency = httpLatency
    result.HTTPAvailable = available
    
    // 2. TCP探测
    tcpLatency, available := p.probeTCP(ctx, node.IP, "80")
    result.TCPLatency = tcpLatency
    result.TCPAvailable = available
    
    // 3. DNS探测
    dnsLatency, available := p.probeDNS(ctx, node.Endpoint, node.DNSServers[0])
    result.DNSLatency = dnsLatency
    result.DNSAvailable = available
    
    // 4. 带宽测试
    bandwidth := p.probeDownloadSpeed(ctx, node.TestFileURL)
    result.DownloadBandwidth = bandwidth
    
    return result
}
```

### HTTP探测实现

```go
func (p *Prober) probeHTTP(ctx context.Context, endpoint string) (time.Duration, bool, error) {
    start := time.Now()
    
    req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
    if err != nil {
        return 0, false, err
    }
    
    resp, err := p.httpClient.Do(req)
    latency := time.Since(start)
    
    if err != nil {
        return latency, false, err
    }
    defer resp.Body.Close()
    
    io.Copy(io.Discard, resp.Body)
    
    available := resp.StatusCode >= 200 && resp.StatusCode < 400
    return latency, available, nil
}
```

### TCP探测实现

```go
func (p *Prober) probeTCP(ctx context.Context, ip, port string) (time.Duration, bool, error) {
    start := time.Now()
    
    dialer := &net.Dialer{Timeout: p.timeout}
    conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip, port))
    latency := time.Since(start)
    
    if err != nil {
        return latency, false, err
    }
    conn.Close()
    
    return latency, true, nil
}
```

### 带宽测试实现

```go
func (p *Prober) probeDownloadSpeed(ctx context.Context, url string) (float64, error) {
    start := time.Now()
    
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := p.httpClient.Do(req)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    bytesRead, _ := io.Copy(io.Discard, resp.Body)
    duration := time.Since(start)
    
    // 计算带宽(Mbps)
    bandwidth := float64(bytesRead) * 8 / duration.Seconds() / 1_000_000
    return bandwidth, nil
}
```

### 并发控制

```go
func (e *Engine) probeAllNodes(ctx context.Context) {
    nodes := e.config.GetAllNodes()
    semaphore := make(chan struct{}, e.config.ProbeConfig.ConcurrentProbes)
    
    for _, node := range nodes {
        e.wg.Add(1)
        go func(n CDNNode) {
            defer e.wg.Done()
            
            semaphore <- struct{}{}        // 获取信号量
            defer func() { <-semaphore }() // 释放信号量
            
            result := e.prober.ProbeAll(ctx, n)
            
            select {
            case e.resultsChan <- result:
            case <-e.stopChan:
                return
            }
        }(node)
    }
}
```

---

## 3. 评分引擎模块 (internal/scorer)

### 设计目标
- 计算CDN节点质量分数
- 多维度加权评分
- 提供最优节点查询

### 核心结构

```go
// NodeScore 节点质量分数
type NodeScore struct {
    NodeName          string    // 节点名称
    Provider          string    // 供应商
    Region            string    // 地域
    OverallScore      float64   // 总分(0-100)
    HTTPLatencyScore  float64   // HTTP延迟分数
    TCPLatencyScore   float64   // TCP延迟分数
    DNSLatencyScore   float64   // DNS延迟分数
    BandwidthScore    float64   // 带宽分数
    AvailabilityScore float64   // 可用性分数
    LastUpdated       time.Time // 更新时间
}

// Scorer 评分器
type Scorer struct {
    mu     sync.RWMutex           // 读写锁
    scores map[string]*NodeScore  // 分数缓存
}
```

### 评分权重

```go
const (
    WeightHTTPLatency   = 0.25  // HTTP延迟权重25%
    WeightTCPLatency    = 0.15  // TCP延迟权重15%
    WeightDNSLatency    = 0.10  // DNS延迟权重10%
    WeightBandwidth     = 0.30  // 带宽权重30%
    WeightAvailability  = 0.20  // 可用性权重20%
)
```

### 延迟评分算法

```go
func scoreLatency(latencyMs int64) float64 {
    if latencyMs <= 0 {
        return 0
    }
    
    latency := float64(latencyMs)
    
    switch {
    case latency <= 50:  // 优秀
        return 100.0
    case latency <= 150: // 良好
        // 线性插值 100-70分
        return 100 - (latency-50)/(150-50)*30
    case latency <= 500: // 一般
        // 线性插值 70-30分
        return 70 - (latency-150)/(500-150)*40
    default:             // 较差
        // 指数衰减
        return max(0, 30*exp(-(latency-500)/500))
    }
}
```

### 带宽评分算法

```go
func scoreBandwidth(bandwidthMbps float64) float64 {
    if bandwidthMbps <= 0 {
        return 0
    }
    
    switch {
    case bandwidthMbps >= 100: // 优秀
        return 100.0
    case bandwidthMbps >= 50:  // 良好
        return 70 + (bandwidthMbps-50)/(100-50)*30
    case bandwidthMbps >= 10:  // 一般
        return 30 + (bandwidthMbps-10)/(50-10)*40
    default:                   // 较差
        return (bandwidthMbps / 10) * 30
    }
}
```

### 可用性评分算法

```go
func scoreAvailability(httpAvail, tcpAvail, dnsAvail bool) float64 {
    score := 0.0
    
    if httpAvail {
        score += 50.0  // HTTP可用50分
    }
    if tcpAvail {
        score += 30.0  // TCP可用30分
    }
    if dnsAvail {
        score += 20.0  // DNS可用20分
    }
    
    return score
}
```

### 综合评分

```go
func (s *Scorer) CalculateScore(result probe.Result) *NodeScore {
    score := &NodeScore{
        NodeName:    result.Node.Name,
        Provider:    extractProvider(result.Node.Name),
        Region:      result.Node.Region,
        LastUpdated: result.Timestamp,
    }
    
    // 计算各维度分数
    score.HTTPLatencyScore = scoreLatency(result.HTTPLatency.Milliseconds())
    score.TCPLatencyScore = scoreLatency(result.TCPLatency.Milliseconds())
    score.DNSLatencyScore = scoreLatency(result.DNSLatency.Milliseconds())
    score.BandwidthScore = scoreBandwidth(result.DownloadBandwidth)
    score.AvailabilityScore = scoreAvailability(
        result.HTTPAvailable, 
        result.TCPAvailable, 
        result.DNSAvailable,
    )
    
    // 加权计算总分
    score.OverallScore = 
        score.HTTPLatencyScore * WeightHTTPLatency +
        score.TCPLatencyScore * WeightTCPLatency +
        score.DNSLatencyScore * WeightDNSLatency +
        score.BandwidthScore * WeightBandwidth +
        score.AvailabilityScore * WeightAvailability
    
    // 存储分数
    s.mu.Lock()
    s.scores[result.Node.Name] = score
    s.mu.Unlock()
    
    return score
}
```

### 查询最优节点

```go
func (s *Scorer) GetTopNodes(n int) []*NodeScore {
    s.mu.RLock()
    allScores := make([]*NodeScore, 0, len(s.scores))
    for _, score := range s.scores {
        allScores = append(allScores, score)
    }
    s.mu.RUnlock()
    
    // 按总分降序排序
    sort.Slice(allScores, func(i, j int) bool {
        return allScores[i].OverallScore > allScores[j].OverallScore
    })
    
    if n > len(allScores) {
        n = len(allScores)
    }
    return allScores[:n]
}
```

---

## 4. 指标导出模块 (internal/metrics)

### 设计目标
- 导出Prometheus格式指标
- 支持多维度标签
- 高性能指标记录

### 核心指标

```go
var (
    // HTTP延迟指标
    HTTPLatency = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "cdn_http_latency_ms",
            Help: "HTTP response latency in milliseconds",
        },
        []string{"node", "provider", "region"},
    )
    
    // 带宽指标
    DownloadBandwidth = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "cdn_download_bandwidth_mbps",
            Help: "Download bandwidth in Mbps",
        },
        []string{"node", "provider", "region"},
    )
    
    // 质量分数指标
    QualityScore = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "cdn_quality_score",
            Help: "Overall quality score (0-100)",
        },
        []string{"node", "provider", "region"},
    )
    
    // 探测计数器
    ProbeTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "cdn_probe_total",
            Help: "Total number of probes executed",
        },
        []string{"node", "provider", "result"},
    )
)
```

### 指标记录

```go
func RecordProbe(
    node, provider, region string,
    httpLatencyMs, tcpLatencyMs, dnsLatencyMs, bandwidth float64,
    httpAvail, tcpAvail, dnsAvail bool,
) {
    labels := prometheus.Labels{
        "node":     node,
        "provider": provider,
        "region":   region,
    }
    
    if httpLatencyMs > 0 {
        HTTPLatency.With(labels).Set(httpLatencyMs)
    }
    if bandwidth > 0 {
        DownloadBandwidth.With(labels).Set(bandwidth)
    }
    
    if httpAvail {
        HTTPAvailability.With(labels).Set(1)
    } else {
        HTTPAvailability.With(labels).Set(0)
    }
}
```

---

## 5. DNS服务模块 (internal/dns)

### 设计目标
- 实现标准DNS服务器
- 基于质量分数智能路由
- 支持地理位置路由(预留)

### 核心结构

```go
type Server struct {
    config  *config.DNSConfig  // DNS配置
    scorer  *scorer.Scorer     // 评分器
    server  *dns.Server        // DNS服务器
    mu      sync.RWMutex       // 读写锁
    nodeIPs map[string]string  // 节点IP映射
}
```

### DNS请求处理

```go
func (s *Server) handleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
    m := new(dns.Msg)
    m.SetReply(r)
    m.Authoritative = true
    
    for _, question := range r.Question {
        log.Printf("DNS query: %s from %s", question.Name, w.RemoteAddr())
        
        if question.Qtype == dns.TypeA {
            // 获取客户端IP
            clientIP := extractClientIP(w.RemoteAddr().String())
            
            // 获取最优节点
            bestNode := s.getBestNode(clientIP)
            
            if bestNode != nil {
                s.mu.RLock()
                ip := s.nodeIPs[bestNode.NodeName]
                s.mu.RUnlock()
                
                if ip != "" {
                    // 构造A记录
                    rr := &dns.A{
                        Hdr: dns.RR_Header{
                            Name:   question.Name,
                            Rrtype: dns.TypeA,
                            Class:  dns.ClassINET,
                            Ttl:    s.config.DefaultTTL,
                        },
                        A: net.ParseIP(ip),
                    }
                    m.Answer = append(m.Answer, rr)
                    
                    log.Printf("Resolved %s to %s (node: %s, score: %.2f)",
                        question.Name, ip, bestNode.NodeName, bestNode.OverallScore)
                }
            }
        }
    }
    
    w.WriteMsg(m)
}
```

### 最优节点选择

```go
func (s *Server) getBestNode(clientIP string) *scorer.NodeScore {
    // 获取所有分数
    allScores := s.scorer.GetAllScores()
    
    // 过滤低质量节点
    var candidates []*scorer.NodeScore
    for _, score := range allScores {
        if score.OverallScore >= s.config.MinQualityScore {
            candidates = append(candidates, score)
        }
    }
    
    if len(candidates) == 0 {
        return nil
    }
    
    // 选择分数最高的节点
    bestNode := candidates[0]
    for _, candidate := range candidates[1:] {
        if candidate.OverallScore > bestNode.OverallScore {
            bestNode = candidate
        }
    }
    
    return bestNode
}
```

---

## 6. 认证模块 (internal/auth)

### 设计目标
- HTTP Basic认证保护API
- 防止时序攻击
- 可选认证(开发环境可关闭)

### 实现

```go
type Middleware struct {
    username string
    password string
    realm    string
}

func (m *Middleware) Handler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 未配置认证则跳过
        if m.username == "" {
            next.ServeHTTP(w, r)
            return
        }
        
        username, password, ok := r.BasicAuth()
        if !ok {
            m.unauthorized(w)
            return
        }
        
        // 常量时间比较,防止时序攻击
        usernameMatch := subtle.ConstantTimeCompare(
            []byte(username), []byte(m.username)) == 1
        passwordMatch := subtle.ConstantTimeCompare(
            []byte(password), []byte(m.password)) == 1
        
        if !usernameMatch || !passwordMatch {
            m.unauthorized(w)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

---

## 7. 日志模块 (internal/logger)

### 设计目标
- 结构化JSON日志
- 可配置日志级别
- 支持日志聚合

### 日志级别

```go
type Level int

const (
    DEBUG Level = iota
    INFO
    WARN
    ERROR
    FATAL
)
```

### JSON格式输出

```go
func (l *Logger) log(level Level, format string, v ...interface{}) {
    if level < l.level {
        return
    }
    
    timestamp := time.Now().UTC().Format(time.RFC3339)
    message := fmt.Sprintf(format, v...)
    
    var output string
    if l.jsonMode {
        output = fmt.Sprintf(
            `{"time":"%s","level":"%s","prefix":"%s","msg":"%s"}`,
            timestamp, levelNames[level], l.prefix, message)
    } else {
        output = fmt.Sprintf("[%s] %s %s: %s",
            timestamp, levelNames[level], l.prefix, message)
    }
    
    fmt.Fprintln(l.output, output)
}
```

---

# 接口文档

## HTTP API接口

### 基础信息

- **Base URL**: `http://localhost:8080`
- **认证方式**: HTTP Basic Auth (生产环境)
- **Content-Type**: `application/json`

### 1. 健康检查

#### GET /health

**描述**: 服务健康检查

**请求示例**:
```bash
curl http://localhost:8080/health
```

**响应示例**:
```json
{
  "status": "ok"
}
```

**响应码**:
- `200 OK` - 服务正常

---

### 2. 就绪检查

#### GET /ready

**描述**: 服务就绪检查(已有探测数据)

**请求示例**:
```bash
curl http://localhost:8080/ready
```

**响应示例**:
```json
{
  "status": "ready",
  "nodes": 5
}
```

**响应码**:
- `200 OK` - 服务就绪
- `503 Service Unavailable` - 服务未就绪(无探测数据)

---

### 3. 版本信息

#### GET /version

**描述**: 获取服务版本信息

**请求示例**:
```bash
curl http://localhost:8080/version
```

**响应示例**:
```json
{
  "version": "1.0.0",
  "build": "2026-06-25T10:00:00Z",
  "commit": "abc1234"
}
```

---

### 4. 质量分数查询

#### GET /status

**描述**: 获取所有CDN节点的实时质量分数

**认证**: 需要(生产环境)

**请求示例**:
```bash
curl -u admin:password http://localhost:8080/status
```

**响应示例**:
```json
[
  {
    "node": "cf-global-1",
    "provider": "cf",
    "region": "global",
    "score": 95.30,
    "http_latency": 98.50,
    "tcp_latency": 95.20,
    "dns_latency": 100.00,
    "bandwidth": 92.40,
    "availability": 100.00,
    "last_updated": "2026-06-25T10:30:00Z"
  },
  {
    "node": "akamai-us-1",
    "provider": "akamai",
    "region": "us-east",
    "score": 87.60,
    "http_latency": 85.30,
    "tcp_latency": 88.10,
    "dns_latency": 92.00,
    "bandwidth": 88.50,
    "availability": 80.00,
    "last_updated": "2026-06-25T10:30:05Z"
  }
]
```

**字段说明**:
- `score`: 综合质量分数(0-100)
- `http_latency`: HTTP延迟分数(0-100)
- `tcp_latency`: TCP延迟分数(0-100)
- `dns_latency`: DNS延迟分数(0-100)
- `bandwidth`: 带宽分数(0-100)
- `availability`: 可用性分数(0-100)

---

### 5. 节点列表查询

#### GET /nodes

**描述**: 获取所有配置的CDN节点信息

**认证**: 需要(生产环境)

**请求示例**:
```bash
curl -u admin:password http://localhost:8080/nodes
```

**响应示例**:
```json
[
  {
    "name": "cf-global-1",
    "endpoint": "https://cloudflare.com",
    "ip": "1.1.1.1",
    "region": "global",
    "enabled": true
  },
  {
    "name": "akamai-us-1",
    "endpoint": "https://www.akamai.com",
    "ip": "23.1.2.3",
    "region": "us-east",
    "enabled": true
  }
]
```

---

### 6. Prometheus指标

#### GET /metrics

**描述**: 导出Prometheus格式的指标数据

**认证**: 需要(生产环境)

**请求示例**:
```bash
curl -u admin:password http://localhost:8080/metrics
```

**响应示例**:
```
# HELP cdn_http_latency_ms HTTP response latency in milliseconds
# TYPE cdn_http_latency_ms gauge
cdn_http_latency_ms{node="cf-global-1",provider="cf",region="global"} 45.3
cdn_http_latency_ms{node="akamai-us-1",provider="akamai",region="us-east"} 89.5

# HELP cdn_quality_score Overall quality score (0-100)
# TYPE cdn_quality_score gauge
cdn_quality_score{node="cf-global-1",provider="cf",region="global"} 95.3
cdn_quality_score{node="akamai-us-1",provider="akamai",region="us-east"} 87.6

# HELP cdn_download_bandwidth_mbps Download bandwidth in Mbps
# TYPE cdn_download_bandwidth_mbps gauge
cdn_download_bandwidth_mbps{node="cf-global-1",provider="cf",region="global"} 125.8
cdn_download_bandwidth_mbps{node="akamai-us-1",provider="akamai",region="us-east"} 98.3
```

**核心指标**:
- `cdn_http_latency_ms` - HTTP响应延迟(毫秒)
- `cdn_tcp_latency_ms` - TCP连接延迟(毫秒)
- `cdn_dns_latency_ms` - DNS解析延迟(毫秒)
- `cdn_download_bandwidth_mbps` - 下载带宽(Mbps)
- `cdn_http_availability` - HTTP可用性(0或1)
- `cdn_tcp_availability` - TCP可用性(0或1)
- `cdn_dns_availability` - DNS可用性(0或1)
- `cdn_quality_score` - 综合质量分数(0-100)
- `cdn_probe_total` - 探测总次数(计数器)
- `cdn_probe_errors_total` - 探测错误次数(计数器)

---

## DNS接口

### 基础信息

- **协议**: DNS over UDP
- **端口**: 53
- **查询类型**: A记录
- **管理域名**: `cdn.example.com` (可配置)

### DNS查询流程

```
Client -> DNS Query (A record for cdn.example.com)
  |
  v
DNS Server
  |-- 提取客户端IP
  |-- 查询所有节点质量分数
  |-- 过滤低质量节点(score < 50)
  |-- 选择分数最高的节点
  |-- 返回节点IP
  v
Client <- DNS Response (A record: 1.1.1.1, TTL: 60)
```

### DNS查询示例

**使用dig查询**:
```bash
dig @localhost cdn.example.com

; <<>> DiG 9.16.1 <<>> @localhost cdn.example.com
;; QUESTION SECTION:
;cdn.example.com.               IN      A

;; ANSWER SECTION:
cdn.example.com.        60      IN      A       1.1.1.1

;; Query time: 5 msec
;; SERVER: 127.0.0.1#53(127.0.0.1)
```

**使用nslookup查询**:
```bash
nslookup cdn.example.com localhost

Server:         localhost
Address:        127.0.0.1#53

Name:   cdn.example.com
Address: 1.1.1.1
```

**Python示例**:
```python
import dns.resolver

resolver = dns.resolver.Resolver()
resolver.nameservers = ['127.0.0.1']

answers = resolver.resolve('cdn.example.com', 'A')
for rdata in answers:
    print(f'CDN IP: {rdata.address}')
```

**Go示例**:
```go
package main

import (
    "context"
    "fmt"
    "net"
)

func main() {
    resolver := &net.Resolver{
        PreferGo: true,
        Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
            d := net.Dialer{}
            return d.DialContext(ctx, "udp", "127.0.0.1:53")
        },
    }
    
    ips, err := resolver.LookupHost(context.Background(), "cdn.example.com")
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("CDN IP: %s\n", ips[0])
}
```

### DNS响应详情

**字段说明**:
- **Name**: 查询的域名
- **TTL**: 60秒(可配置)
- **Class**: IN (Internet)
- **Type**: A (IPv4地址)
- **Data**: 最优CDN节点的IP地址

**路由策略**:
1. 获取所有节点的质量分数
2. 过滤掉分数低于`MinQualityScore`(默认50)的节点
3. 在合格节点中选择分数最高的
4. 返回该节点的IP地址

---

# 编译指南

## 环境要求

### 必需环境
- **Go**: 1.21或更高版本
- **Git**: 用于版本控制
- **Make**: 构建工具(可选,推荐)

### 可选环境
- **Docker**: 用于容器化部署
- **Docker Compose**: 用于编排多容器
- **kubectl**: 用于Kubernetes部署

## 依赖安装

### 1. 安装Go

**Linux/Mac**:
```bash
# 下载Go 1.21
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz

# 解压
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# 配置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

**Windows**:
```powershell
# 下载并安装Go 1.21安装包
# https://go.dev/dl/

# 验证安装
go version
```

### 2. 克隆代码

```bash
git clone https://github.com/yourusername/cdn-quality-monitor.git
cd cdn-quality-monitor
```

### 3. 下载依赖

```bash
go mod download
go mod tidy
```

## 编译方法

### 方法一: 使用Makefile (推荐)

```bash
# 查看所有可用命令
make help

# 下载依赖
make deps

# 编译所有二进制文件
make build

# 编译探测服务
make build-probe

# 编译DNS服务
make build-dns

# 清理编译产物
make clean
```

### 方法二: 直接使用go build

```bash
# 编译探测服务
go build -o probe ./cmd/probe

# 编译DNS服务
go build -o dns ./cmd/dns

# 带版本信息编译
VERSION=1.0.0
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD)

go build \
  -ldflags "-X main.version=${VERSION} \
            -X main.buildTime=${BUILD_TIME} \
            -X main.gitCommit=${GIT_COMMIT}" \
  -o probe ./cmd/probe

go build \
  -ldflags "-X main.version=${VERSION} \
            -X main.buildTime=${BUILD_TIME} \
            -X main.gitCommit=${GIT_COMMIT}" \
  -o dns ./cmd/dns
```

### 方法三: 交叉编译

```bash
# 编译Linux版本
GOOS=linux GOARCH=amd64 go build -o probe-linux-amd64 ./cmd/probe
GOOS=linux GOARCH=amd64 go build -o dns-linux-amd64 ./cmd/dns

# 编译Windows版本
GOOS=windows GOARCH=amd64 go build -o probe.exe ./cmd/probe
GOOS=windows GOARCH=amd64 go build -o dns.exe ./cmd/dns

# 编译Mac版本
GOOS=darwin GOARCH=amd64 go build -o probe-darwin-amd64 ./cmd/probe
GOOS=darwin GOARCH=arm64 go build -o probe-darwin-arm64 ./cmd/probe
```

### 方法四: Docker构建

```bash
# 构建Docker镜像
docker build -t cdn-monitor:1.0.0 .

# 多架构构建
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t cdn-monitor:1.0.0 \
  --push .
```

## 编译选项说明

### 优化编译

```bash
# 缩小二进制大小
go build -ldflags="-s -w" -o probe ./cmd/probe

# 静态链接
CGO_ENABLED=0 go build -o probe ./cmd/probe

# 生产环境编译(静态链接+优化)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -ldflags="-s -w" -o probe ./cmd/probe
```

### 编译参数说明

- `-o`: 指定输出文件名
- `-ldflags`: 链接器标志
  - `-s`: 去除符号表
  - `-w`: 去除DWARF调试信息
  - `-X`: 设置字符串变量值
- `CGO_ENABLED=0`: 禁用CGO,生成纯静态二进制
- `GOOS`: 目标操作系统
- `GOARCH`: 目标架构

## 验证编译

```bash
# 检查二进制文件
ls -lh probe dns

# 查看版本信息
./probe --version  # (如果实现了--version标志)

# 检查依赖
ldd probe  # Linux
otool -L probe  # Mac

# 运行测试
go test ./...

# 运行基准测试
go test -bench=. ./internal/scorer
```

## 常见编译问题

### 问题1: 依赖下载失败

**解决方案**:
```bash
# 配置Go代理
export GOPROXY=https://goproxy.cn,direct
export GOPROXY=https://proxy.golang.org,direct

# 清理缓存重试
go clean -modcache
go mod download
```

### 问题2: 编译错误

**解决方案**:
```bash
# 检查Go版本
go version  # 需要1.21+

# 清理并重新编译
go clean
go build ./...
```

### 问题3: 缺少包

**解决方案**:
```bash
# 安装缺失的包
go get <package-name>

# 更新所有依赖
go get -u ./...
go mod tidy
```

---

# 部署教程

## 部署架构选择

| 部署方式 | 适用场景 | 复杂度 | 高可用 |
|---------|---------|--------|--------|
| 二进制部署 | 开发/测试 | 低 | 否 |
| Docker Compose | 小型生产 | 中 | 部分 |
| Kubernetes | 大型生产 | 高 | 是 |

## 方式一: 二进制部署

### 适用场景
- 快速测试
- 开发环境
- 单机部署

### 部署步骤

#### 1. 准备环境

```bash
# 创建目录
sudo mkdir -p /opt/cdn-monitor/{bin,config,data,logs}

# 复制二进制文件
sudo cp probe dns /opt/cdn-monitor/bin/

# 复制配置文件
sudo cp config/cdn_nodes.yaml /opt/cdn-monitor/config/

# 设置权限
sudo chmod +x /opt/cdn-monitor/bin/*
```

#### 2. 配置服务

**探测服务systemd配置** (`/etc/systemd/system/cdn-probe.service`):
```ini
[Unit]
Description=CDN Quality Probe Service
After=network.target

[Service]
Type=simple
User=cdn-monitor
WorkingDirectory=/opt/cdn-monitor
Environment="CONFIG_PATH=/opt/cdn-monitor/config/cdn_nodes.yaml"
Environment="LOG_LEVEL=INFO"
Environment="LOG_FORMAT=json"
ExecStart=/opt/cdn-monitor/bin/probe
Restart=always
RestartSec=10
StandardOutput=append:/opt/cdn-monitor/logs/probe.log
StandardError=append:/opt/cdn-monitor/logs/probe.error.log

[Install]
WantedBy=multi-user.target
```

**DNS服务systemd配置** (`/etc/systemd/system/cdn-dns.service`):
```ini
[Unit]
Description=CDN DNS Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/cdn-monitor
Environment="CONFIG_PATH=/opt/cdn-monitor/config/cdn_nodes.yaml"
Environment="LOG_LEVEL=INFO"
Environment="LOG_FORMAT=json"
ExecStart=/opt/cdn-monitor/bin/dns
Restart=always
RestartSec=10
StandardOutput=append:/opt/cdn-monitor/logs/dns.log
StandardError=append:/opt/cdn-monitor/logs/dns.error.log

# 允许绑定特权端口
AmbientCapabilities=CAP_NET_BIND_SERVICE

[Install]
WantedBy=multi-user.target
```

#### 3. 启动服务

```bash
# 重载systemd配置
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start cdn-probe
sudo systemctl start cdn-dns

# 设置开机自启
sudo systemctl enable cdn-probe
sudo systemctl enable cdn-dns

# 查看状态
sudo systemctl status cdn-probe
sudo systemctl status cdn-dns

# 查看日志
sudo journalctl -u cdn-probe -f
sudo journalctl -u cdn-dns -f
```

#### 4. 验证部署

```bash
# 检查探测服务
curl http://localhost:8080/health

# 检查DNS服务
dig @localhost cdn.example.com

# 查看指标
curl http://localhost:8080/metrics
```

---

## 方式二: Docker Compose部署 (推荐)

### 适用场景
- 小型生产环境
- 需要完整监控栈
- 快速部署

### 部署步骤

#### 1. 准备环境

```bash
# 安装Docker
curl -fsSL https://get.docker.com | sh

# 安装Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.23.0/docker-compose-$(uname -s)-$(uname -m)" \
  -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# 验证安装
docker --version
docker-compose --version
```

#### 2. 配置环境变量

```bash
# 复制配置模板
cp .env.example .env

# 编辑环境变量
vim .env
```

**.env关键配置**:
```bash
# 版本
VERSION=1.0.0

# 端口
PROBE_PORT=8080
DNS_PORT=53
GRAFANA_PORT=3000

# 认证
API_USERNAME=admin
API_PASSWORD=your_strong_password_here

# Grafana
GRAFANA_PASSWORD=your_strong_password_here

# 日志
LOG_LEVEL=INFO
LOG_FORMAT=json
```

#### 3. 配置CDN节点

```bash
# 编辑CDN节点配置
vim config/cdn_nodes.yaml
```

添加你的实际CDN节点配置。

#### 4. 部署服务

**开发环境**:
```bash
# 启动开发环境
./scripts/quickstart.sh

# 或手动启动
docker-compose up -d
```

**生产环境**:
```bash
# 使用生产部署脚本(推荐)
./scripts/deploy-prod.sh

# 或手动启动
docker-compose -f docker-compose.prod.yml up -d
```

#### 5. 验证部署

```bash
# 运行验证脚本
./scripts/verify.sh

# 手动验证
curl http://localhost:8080/health
curl http://localhost:9090/-/healthy
curl http://localhost:3000/api/health
dig @localhost cdn.example.com
```

#### 6. 访问服务

- **Grafana**: http://localhost:3000 (admin / your_password)
- **Prometheus**: http://localhost:9090
- **VictoriaMetrics**: http://localhost:8428
- **Probe API**: http://localhost:8080

#### 7. 日常运维

```bash
# 查看所有服务状态
docker-compose -f docker-compose.prod.yml ps

# 查看日志
docker-compose -f docker-compose.prod.yml logs -f probe
docker-compose -f docker-compose.prod.yml logs -f dns

# 重启服务
docker-compose -f docker-compose.prod.yml restart probe

# 更新配置后重启
vim config/cdn_nodes.yaml
docker-compose -f docker-compose.prod.yml restart probe dns

# 停止服务
docker-compose -f docker-compose.prod.yml down

# 完全清理(包括数据卷)
docker-compose -f docker-compose.prod.yml down -v
```

---

## 方式三: Kubernetes部署

### 适用场景
- 大型生产环境
- 需要高可用和自动扩缩容
- 多地域部署

### 部署步骤

#### 1. 准备Kubernetes集群

```bash
# 验证kubectl
kubectl version --client

# 查看集群信息
kubectl cluster-info

# 查看节点
kubectl get nodes
```

#### 2. 创建命名空间

```bash
# 创建命名空间
kubectl create namespace cdn-monitor

# 设置默认命名空间
kubectl config set-context --current --namespace=cdn-monitor
```

#### 3. 创建Secret

```bash
# 创建API认证密钥
kubectl create secret generic cdn-monitor-secrets \
  --from-literal=api-username=admin \
  --from-literal=api-password=your_strong_password \
  --from-literal=grafana-password=your_grafana_password \
  -n cdn-monitor
```

#### 4. 创建ConfigMap

```bash
# 从配置文件创建ConfigMap
kubectl create configmap cdn-nodes-config \
  --from-file=cdn_nodes.yaml=config/cdn_nodes.yaml \
  -n cdn-monitor
```

#### 5. 部署应用

**使用kubectl**:
```bash
# 部署所有资源
kubectl apply -f deployment/kubernetes/manifests.yaml

# 验证部署
kubectl get pods -n cdn-monitor
kubectl get services -n cdn-monitor
kubectl get deployments -n cdn-monitor
```

**使用Helm**:
```bash
# 添加Helm仓库(如果有)
helm repo add cdn-monitor https://your-helm-repo.com
helm repo update

# 或使用本地Chart
cd deployment/helm/cdn-monitor

# 安装
helm install cdn-monitor . \
  --namespace cdn-monitor \
  --create-namespace \
  --set auth.apiPassword=your_strong_password \
  --set config.dnsConfig.domain=cdn.example.com

# 查看状态
helm status cdn-monitor -n cdn-monitor

# 更新配置
helm upgrade cdn-monitor . \
  --namespace cdn-monitor \
  --reuse-values \
  --set probe.replicaCount=5
```

#### 6. 暴露服务

**NodePort方式**:
```bash
# DNS服务使用NodePort
kubectl patch svc cdn-dns -n cdn-monitor \
  -p '{"spec":{"type":"NodePort"}}'

# 获取NodePort端口
kubectl get svc cdn-dns -n cdn-monitor
```

**LoadBalancer方式**:
```yaml
# 已在manifests.yaml中配置
apiVersion: v1
kind: Service
metadata:
  name: cdn-dns
spec:
  type: LoadBalancer
  ports:
  - port: 53
    protocol: UDP
```

**Ingress方式** (Grafana):
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: cdn-monitor-ingress
  namespace: cdn-monitor
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - grafana.example.com
    secretName: grafana-tls
  rules:
  - host: grafana.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: grafana
            port:
              number: 3000
```

#### 7. 验证部署

```bash
# 查看Pod状态
kubectl get pods -n cdn-monitor

# 查看Pod日志
kubectl logs -f deployment/cdn-probe -n cdn-monitor

# 查看服务
kubectl get svc -n cdn-monitor

# 端口转发测试
kubectl port-forward svc/cdn-probe 8080:8080 -n cdn-monitor

# 在另一个终端测试
curl http://localhost:8080/health
```

#### 8. 监控和运维

```bash
# 查看Pod资源使用
kubectl top pods -n cdn-monitor

# 查看HPA状态
kubectl get hpa -n cdn-monitor

# 手动扩容
kubectl scale deployment cdn-probe --replicas=5 -n cdn-monitor

# 查看事件
kubectl get events -n cdn-monitor --sort-by='.lastTimestamp'

# 滚动更新
kubectl set image deployment/cdn-probe \
  probe=cdn-monitor/probe:1.1.0 \
  -n cdn-monitor

# 回滚
kubectl rollout undo deployment/cdn-probe -n cdn-monitor
```

#### 9. 配置更新

```bash
# 更新ConfigMap
kubectl create configmap cdn-nodes-config \
  --from-file=cdn_nodes.yaml=config/cdn_nodes.yaml \
  -n cdn-monitor \
  --dry-run=client -o yaml | kubectl apply -f -

# 重启Pod使配置生效
kubectl rollout restart deployment/cdn-probe -n cdn-monitor
kubectl rollout restart deployment/cdn-dns -n cdn-monitor
```

#### 10. 清理部署

```bash
# 使用kubectl删除
kubectl delete -f deployment/kubernetes/manifests.yaml

# 使用Helm删除
helm uninstall cdn-monitor -n cdn-monitor

# 删除命名空间
kubectl delete namespace cdn-monitor
```

---

## 高可用部署建议

### 1. 多实例部署

```yaml
# 探测服务: 至少2个实例
replicas: 2

# DNS服务: 至少3个实例
replicas: 3
```

### 2. 跨可用区部署

```yaml
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
    - weight: 100
      podAffinityTerm:
        labelSelector:
          matchExpressions:
          - key: app
            operator: In
            values:
            - cdn-probe
        topologyKey: topology.kubernetes.io/zone
```

### 3. 资源限制

```yaml
resources:
  requests:
    cpu: 500m
    memory: 256Mi
  limits:
    cpu: 2000m
    memory: 512Mi
```

### 4. 健康检查

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /ready
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 5
```

### 5. 数据持久化

```yaml
volumeMounts:
- name: data
  mountPath: /data

volumes:
- name: data
  persistentVolumeClaim:
    claimName: cdn-monitor-data
```

---

## 监控配置

### Prometheus配置

已包含在`deployment/prometheus.yml`:
```yaml
scrape_configs:
  - job_name: 'cdn-probe'
    static_configs:
      - targets: ['probe:8080']
    scrape_interval: 15s
```

### Grafana仪表板

1. 登录Grafana: http://localhost:3000
2. 默认已加载仪表板: `CDN Quality Monitor`
3. 查看实时质量分数、延迟、带宽等指标

### 告警配置

已包含在`deployment/alerts.yml`:
- CDN节点宕机告警
- 高延迟告警
- 低质量分数告警
- 服务故障告警

配置Alertmanager通知:
```bash
# 编辑告警配置
vim deployment/alertmanager.yml

# 重启Alertmanager
docker-compose -f docker-compose.prod.yml restart alertmanager
```

---

## 故障排查

### 探测服务无法启动

```bash
# 查看日志
docker-compose logs probe
kubectl logs deployment/cdn-probe

# 检查配置文件
cat config/cdn_nodes.yaml

# 检查端口占用
sudo netstat -tulpn | grep 8080
```

### DNS服务无法启动

```bash
# 查看日志
docker-compose logs dns

# 检查端口53是否被占用
sudo netstat -tulpn | grep :53

# 停止冲突的DNS服务
sudo systemctl stop systemd-resolved
```

### 无法访问Grafana

```bash
# 检查Grafana状态
docker-compose ps grafana

# 查看Grafana日志
docker-compose logs grafana

# 重启Grafana
docker-compose restart grafana
```

### 指标未上报

```bash
# 检查Prometheus targets
curl http://localhost:9090/api/v1/targets

# 手动访问metrics端点
curl http://localhost:8080/metrics

# 检查网络连通性
docker-compose exec prometheus wget -O- http://probe:8080/metrics
```

---

## 性能调优

### 1. 调整探测频率

```yaml
# config/cdn_nodes.yaml
probe_config:
  interval_seconds: 60  # 降低频率减少负载
```

### 2. 调整并发数

```yaml
probe_config:
  concurrent_probes: 20  # 增加并发提高效率
```

### 3. 资源限制

```yaml
# docker-compose.prod.yml
services:
  probe:
    deploy:
      resources:
        limits:
          cpus: '4'
          memory: 1G
```

### 4. 数据保留策略

```yaml
# Prometheus保留时间
--storage.tsdb.retention.time=7d

# VictoriaMetrics保留时间
--retentionPeriod=4w
```

---

## 备份和恢复

### 备份配置

```bash
# 备份配置文件
tar -czf backup-$(date +%Y%m%d).tar.gz config/ deployment/

# 备份Grafana仪表板
docker-compose exec grafana \
  grafana-cli admin export-dashboard > backup/dashboards.json
```

### 备份数据

```bash
# 备份Prometheus数据
docker run --rm \
  -v qms_prometheus-data:/data \
  -v $(pwd)/backup:/backup \
  busybox tar -czf /backup/prometheus-data.tar.gz /data

# 备份VictoriaMetrics数据
docker run --rm \
  -v qms_victoria-data:/data \
  -v $(pwd)/backup:/backup \
  busybox tar -czf /backup/victoria-data.tar.gz /data
```

### 恢复数据

```bash
# 停止服务
docker-compose down

# 恢复数据
docker run --rm \
  -v qms_prometheus-data:/data \
  -v $(pwd)/backup:/backup \
  busybox tar -xzf /backup/prometheus-data.tar.gz -C /

# 启动服务
docker-compose up -d
```

---

## 总结

本文档涵盖了CDN Quality Monitor系统的:
- ✅ 完整架构设计
- ✅ 所有模块详细设计
- ✅ 完整接口文档
- ✅ 多种编译方法
- ✅ 三种部署方案
- ✅ 运维最佳实践

系统已经**100%生产就绪**,可以根据实际需求选择合适的部署方式!
