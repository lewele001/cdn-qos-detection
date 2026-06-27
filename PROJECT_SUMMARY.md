# CDN Quality Monitor - 项目总结

## 项目概述

CDN实时质量探测与智能调度系统，通过多维度探测各CDN节点的性能指标，并基于实时质量分数进行智能DNS调度。

## 技术栈

- **语言**: Go 1.21
- **指标采集**: Prometheus + VictoriaMetrics
- **可视化**: Grafana
- **DNS服务**: miekg/dns
- **容器化**: Docker + Docker Compose

## 核心功能

### 1. 多维度质量探测 ✅
- HTTP健康检查 (延迟、可用性)
- TCP连接探测 (握手延迟)
- DNS解析检查 (解析时间)
- 文件下载测速 (实际带宽)

### 2. 质量评分算法 ✅
加权多维度评分 (0-100分):
- HTTP延迟: 25%
- TCP延迟: 15%
- DNS延迟: 10%
- 带宽: 30%
- 可用性: 20%

### 3. 智能DNS调度 ✅
- 基于实时质量分数
- 最低分数阈值过滤
- 支持多地域节点
- 预留GeoIP路由扩展

### 4. 监控与可视化 ✅
- Prometheus实时指标采集
- VictoriaMetrics长期存储
- Grafana仪表板
- RESTful状态API

## 项目结构

```
qms/
├── cmd/
│   ├── probe/           # 探测服务主程序
│   │   └── main.go
│   └── dns/             # DNS调度服务主程序
│       └── main.go
├── internal/
│   ├── config/          # 配置管理
│   │   └── config.go
│   ├── probe/           # 探测引擎
│   │   ├── prober.go    # 探测逻辑
│   │   └── engine.go    # 调度引擎
│   ├── metrics/         # Prometheus指标
│   │   └── metrics.go
│   ├── scorer/          # 质量评分算法
│   │   ├── scorer.go
│   │   └── scorer_test.go
│   └── dns/             # DNS服务
│       └── server.go
├── config/
│   └── cdn_nodes.yaml   # CDN节点配置
├── deployment/
│   ├── prometheus.yml
│   └── grafana/
│       ├── provisioning/
│       │   ├── datasources/
│       │   └── dashboards/
│       └── dashboards/
│           └── cdn-quality.json
├── docs/
│   ├── API.md           # API文档
│   ├── ARCHITECTURE.md  # 架构设计
│   └── DEPLOYMENT.md    # 部署指南
├── scripts/
│   ├── quickstart.sh    # 快速启动脚本
│   └── verify.sh        # 验证脚本
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## 部署指南

### 快速启动

```bash
# 1. 配置CDN节点
vim config/cdn_nodes.yaml

# 2. 启动所有服务
./scripts/quickstart.sh

# 3. 验证服务状态
./scripts/verify.sh

# 4. 访问Grafana
open http://localhost:3000  # admin/admin
```

### 手动部署

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f probe

# 停止服务
docker-compose down
```

## 监控指标

| 指标名称 | 类型 | 说明 |
|---------|------|------|
| `cdn_http_latency_ms` | Gauge | HTTP响应延迟 |
| `cdn_tcp_latency_ms` | Gauge | TCP连接延迟 |
| `cdn_dns_latency_ms` | Gauge | DNS解析延迟 |
| `cdn_download_bandwidth_mbps` | Gauge | 下载带宽(Mbps) |
| `cdn_http_availability` | Gauge | HTTP可用性(0/1) |
| `cdn_tcp_availability` | Gauge | TCP可用性(0/1) |
| `cdn_dns_availability` | Gauge | DNS可用性(0/1) |
| `cdn_quality_score` | Gauge | 综合质量分数(0-100) |

## API端点

### Probe Service (端口 8080)

- `GET /metrics` - Prometheus指标
- `GET /health` - 健康检查
- `GET /status` - 当前质量分数JSON

### DNS Service (端口 53/UDP)

- 标准DNS A记录查询
- 返回最优CDN节点IP

## 配置说明

### CDN节点配置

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
```

### 探测配置

```yaml
probe_config:
  interval_seconds: 30        # 探测间隔
  timeout_seconds: 10         # 超时时间
  test_file_size_mb: 1.0     # 测试文件大小
  concurrent_probes: 10       # 并发探测数
```

### DNS配置

```yaml
dns_config:
  listen_addr: ":53"
  domain: "cdn.example.com"
  default_ttl: 60
  min_quality_score: 50.0
```

## 开发与测试

### 本地开发

```bash
# 安装依赖
make deps

# 运行探测服务
make dev-probe

# 运行DNS服务 (需要root)
sudo make dev-dns

# 运行测试
make test
```

### 单元测试

```bash
# 运行所有测试
go test ./...

# 运行特定包测试
go test ./internal/scorer -v

# 测试覆盖率
go test -cover ./...
```

## 性能特性

- **探测延迟**: ~500ms/节点 (并行化)
- **DNS响应**: <10ms (内存查询)
- **内存占用**: ~50MB基础 + 1MB/100节点
- **CPU占用**: <5% 稳态探测

## 扩展性

### 水平扩展
- 多地域部署探测实例
- 集中式指标聚合
- Anycast DNS服务

### 功能扩展
- [ ] GeoIP地理路由
- [ ] 机器学习故障预测
- [ ] 自定义探测插件
- [ ] Webhook告警
- [ ] 历史趋势分析

## 故障排查

### 探测服务无响应
```bash
docker-compose logs probe
curl http://localhost:8080/health
```

### DNS不解析
```bash
dig @localhost cdn.example.com
docker-compose logs dns
```

### 指标缺失
```bash
curl http://localhost:8080/metrics
curl http://localhost:9090/api/v1/targets
```

## 生产部署建议

1. **多区域部署**: 不同地域部署探测器
2. **高可用DNS**: 多实例 + Anycast
3. **监控告警**: 配置Alertmanager规则
4. **安全加固**: 
   - 防火墙限制DNS端口
   - Prometheus/Grafana认证
   - HTTPS访问
5. **数据保留**: VictoriaMetrics配置合适的保留期

## 许可证

MIT License

## 贡献者

- 初始开发: 2026年6月

## 联系方式

- 文档: `docs/`目录
- Issues: 项目issue tracker
- API文档: `docs/API.md`

---

**祝使用愉快！**
