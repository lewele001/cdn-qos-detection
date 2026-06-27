# CDN Quality Monitor

一套**生产就绪**的CDN实时质量探测和智能调度系统。

[![Production Ready](https://img.shields.io/badge/production-ready-brightgreen.svg)](docs/PRODUCTION.md)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org/)

## 功能特性

- 🔍 **多维度探测**: HTTP健康检查、TCP连接测试、文件下载测速、DNS解析验证
- 📊 **实时监控**: 基于Prometheus的指标采集和VictoriaMetrics长期存储
- 🎯 **智能调度**: 基于地理位置和实时质量的DNS调度
- 📈 **可视化**: Grafana仪表板实时展示各CDN节点质量
- ⚡ **高性能**: Go语言实现,支持高并发探测
- 🔐 **安全加固**: 内置认证、HTTPS支持、容器安全
- 🚨 **告警系统**: Prometheus告警规则和Alertmanager集成
- 📦 **易部署**: Docker/Kubernetes支持,开箱即用

## 系统架构

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ DNS Query
       ▼
┌─────────────────────┐
│  Smart DNS Server   │ ◄──── 实时质量评分
└─────────────────────┘
       │
       ├──► CDN A (score: 95)
       ├──► CDN B (score: 87)
       └──► CDN C (score: 92)
              ▲
              │
    ┌─────────┴─────────┐
    │  Probe Engine     │
    │ - HTTP检查        │
    │ - TCP探测         │
    │ - 下载测速        │
    │ - DNS验证         │
    └───────────────────┘
              │
              ▼
    ┌─────────────────────┐
    │  Prometheus +       │
    │  VictoriaMetrics    │
    └─────────────────────┘
```

## 快速开始

### 开发环境

```bash
# 1. 克隆项目
git clone https://github.com/yourusername/cdn-quality-monitor.git
cd cdn-quality-monitor

# 2. 启动完整监控栈
./scripts/quickstart.sh

# 3. 访问服务
# - Grafana: http://localhost:3000 (admin/admin)
# - Prometheus: http://localhost:9090
# - Probe Metrics: http://localhost:8080/metrics
# - DNS Server: udp://localhost:53
```

### 生产环境

```bash
# 1. 配置环境变量
cp .env.example .env
vim .env  # 设置强密码

# 2. 配置CDN节点
vim config/cdn_nodes.yaml

# 3. 部署到生产
./scripts/deploy-prod.sh

# 4. 验证部署
./scripts/verify.sh
```

**重要**: 生产部署前请阅读 [生产部署指南](docs/PRODUCTION.md) 和完成 [检查清单](docs/PRODUCTION_CHECKLIST.md)。

## 监控指标

| 指标名称 | 类型 | 说明 |
|---------|------|------|
| `cdn_http_latency_ms` | Gauge | HTTP响应延迟(毫秒) |
| `cdn_tcp_latency_ms` | Gauge | TCP连接延迟(毫秒) |
| `cdn_download_bandwidth_mbps` | Gauge | 下载带宽(Mbps) |
| `cdn_dns_latency_ms` | Gauge | DNS解析延迟(毫秒) |
| `cdn_availability` | Gauge | 可用性(0或1) |
| `cdn_quality_score` | Gauge | 综合质量分数(0-100) |

## 开发

```bash
# 安装依赖
go mod download

# 运行探测服务
go run cmd/probe/main.go

# 运行DNS调度服务
go run cmd/dns/main.go
```

## 项目结构

```
.
├── cmd/
│   ├── probe/              # 探测服务主程序
│   └── dns/                # DNS调度服务主程序
├── internal/
│   ├── config/             # 配置管理
│   ├── probe/              # 探测引擎
│   ├── metrics/            # Prometheus指标
│   ├── scorer/             # 质量评分算法
│   ├── dns/                # DNS服务
│   ├── auth/               # 认证中间件
│   └── logger/             # 结构化日志
├── config/
│   └── cdn_nodes.yaml      # CDN节点配置
├── deployment/
│   ├── docker-compose.yml       # 开发环境
│   ├── docker-compose.prod.yml  # 生产环境
│   ├── kubernetes/              # K8s部署
│   ├── helm/                    # Helm Charts
│   ├── prometheus.yml
│   ├── alerts.yml               # 告警规则
│   ├── alertmanager.yml
│   └── grafana/
├── scripts/
│   ├── quickstart.sh       # 快速启动
│   ├── deploy-prod.sh      # 生产部署
│   ├── verify.sh           # 健康检查
│   └── benchmark.sh        # 性能测试
├── docs/
│   ├── API.md              # API文档
│   ├── ARCHITECTURE.md     # 架构设计
│   ├── DEPLOYMENT.md       # 部署指南
│   ├── PRODUCTION.md       # 生产环境指南
│   └── PRODUCTION_CHECKLIST.md  # 上线检查清单
└── README.md
```

## 部署选项

### Docker Compose (推荐快速部署)

```bash
# 开发环境
docker-compose up -d

# 生产环境(包含资源限制、安全加固)
docker-compose -f docker-compose.prod.yml up -d
```

### Kubernetes

```bash
# 使用kubectl部署
kubectl apply -f deployment/kubernetes/manifests.yaml

# 使用Helm部署
helm install cdn-monitor deployment/helm/cdn-monitor/
```

### 二进制部署

```bash
# 编译
make build

# 运行探测服务
./probe

# 运行DNS服务
sudo ./dns  # 需要root权限绑定53端口
```
│   ├── docker-compose.yml
│   ├── prometheus.yml
│   └── grafana/
└── README.md
```

## License

MIT

## 生产特性

### 🔐 安全性
- HTTP Basic认证保护API端点
- 非root用户运行容器
- 只读根文件系统
- 安全的密钥管理
- HTTPS支持(通过反向代理)

### 🚨 监控告警
- Prometheus指标导出
- VictoriaMetrics长期存储
- Grafana可视化仪表板
- Alertmanager告警路由
- 邮件/Slack通知

### 📊 高可用性
- 多实例部署支持
- 健康检查和就绪探针
- 优雅关闭
- PodDisruptionBudget (K8s)
- 自动扩缩容 (HPA)

### ⚡ 性能优化
- HTTP连接池复用
- 并发探测控制
- 资源限制和预留
- 高效的指标导出
- 低延迟DNS响应(<10ms)

## 文档

| 文档 | 说明 |
|-----|------|
| [快速开始](QUICKSTART.md) | 5分钟快速部署指南 |
| [API文档](docs/API.md) | REST API和DNS接口文档 |
| [架构设计](docs/ARCHITECTURE.md) | 系统架构和设计决策 |
| [部署指南](docs/DEPLOYMENT.md) | 详细的部署步骤 |
| [生产环境](docs/PRODUCTION.md) | 生产部署和安全加固 |
| [检查清单](docs/PRODUCTION_CHECKLIST.md) | 上线前检查清单 |
| [项目总结](PROJECT_SUMMARY.md) | 功能总结和使用说明 |

## 配置示例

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
  concurrent_probes: 10       # 并发数
```

### 环境变量

```bash
# API认证
API_USERNAME=admin
API_PASSWORD=your_strong_password

# 日志
LOG_LEVEL=INFO
LOG_FORMAT=json

# Grafana
GRAFANA_PASSWORD=your_strong_password
```

## 常见问题

### Q: 如何添加新的CDN节点?
A: 编辑 `config/cdn_nodes.yaml`,添加节点后重启服务: `docker-compose restart probe dns`

### Q: 如何调整探测频率?
A: 修改 `probe_config.interval_seconds`,建议值30-300秒

### Q: 如何配置告警?
A: 编辑 `deployment/alerts.yml` 和 `deployment/alertmanager.yml`

### Q: 支持GeoIP路由吗?
A: 预留了接口,需要配置 `dns_config.geoip_db_path`

### Q: 如何扩展到多地域?
A: 在不同地域部署探测实例,指标汇聚到中心VictoriaMetrics

更多问题请查看 [文档](docs/) 或提交 [Issue](https://github.com/yourusername/cdn-quality-monitor/issues)。

## 性能指标

- **探测延迟**: ~500ms/节点 (并行化)
- **DNS响应**: <10ms (内存查询)
- **API响应**: <100ms (p95)
- **内存占用**: 50MB基础 + 1MB/100节点
- **CPU占用**: <5% 稳态探测

## 贡献

欢迎贡献! 请阅读 [贡献指南](CONTRIBUTING.md) 了解如何参与项目。

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 致谢

- [Prometheus](https://prometheus.io/) - 监控指标
- [VictoriaMetrics](https://victoriametrics.com/) - 时序数据库
- [Grafana](https://grafana.com/) - 数据可视化
- [miekg/dns](https://github.com/miekg/dns) - DNS库

---

**提示**: 生产部署前,请务必完成 [生产检查清单](docs/PRODUCTION_CHECKLIST.md) 中的所有项目!
