# CDN Quality Monitor - 快速参考卡片

## 🚀 快速命令

### 启动服务
```bash
# 开发环境
docker-compose up -d

# 生产环境
./scripts/deploy-prod.sh
```

### 验证服务
```bash
./scripts/verify.sh
```

### 查看日志
```bash
docker-compose logs -f probe
docker-compose logs -f dns
```

### 重启服务
```bash
docker-compose restart probe dns
```

---

## 📊 核心端点

| 服务 | 地址 | 说明 |
|-----|------|------|
| 健康检查 | http://localhost:8080/health | 服务状态 |
| 就绪检查 | http://localhost:8080/ready | 探测数据就绪 |
| 质量分数 | http://localhost:8080/status | JSON格式分数 |
| Prometheus | http://localhost:8080/metrics | 指标导出 |
| DNS查询 | dig @localhost cdn.example.com | DNS解析 |
| Grafana | http://localhost:3000 | 可视化(admin/password) |

---

## 🔧 配置位置

| 配置项 | 文件路径 | 说明 |
|-------|---------|------|
| CDN节点 | config/cdn_nodes.yaml | 节点列表 |
| 环境变量 | .env | 密码和端口 |
| 告警规则 | deployment/alerts.yml | Prometheus告警 |
| 告警通知 | deployment/alertmanager.yml | 邮件/Slack |

---

## 📈 核心指标

```promql
# 质量分数
cdn_quality_score{node="cf-global-1"}

# HTTP延迟
cdn_http_latency_ms{node="cf-global-1"}

# 下载带宽
cdn_download_bandwidth_mbps{node="cf-global-1"}

# 可用性
cdn_http_availability{node="cf-global-1"}
```

---

## 🔐 生产检查清单

- [ ] 修改所有默认密码
- [ ] 配置防火墙规则
- [ ] 启用HTTPS
- [ ] 配置告警通知
- [ ] 设置数据备份
- [ ] 完成健康检查
- [ ] 阅读 docs/PRODUCTION_CHECKLIST.md

---

## 🐛 故障排查

### 探测服务不工作
```bash
docker-compose logs probe
curl http://localhost:8080/health
```

### DNS不解析
```bash
docker-compose logs dns
dig @localhost cdn.example.com
sudo netstat -tulpn | grep :53
```

### 指标不更新
```bash
curl http://localhost:8080/metrics
curl http://localhost:9090/api/v1/targets
```

---

## 📚 文档索引

| 文档 | 说明 |
|-----|------|
| [README.md](README.md) | 项目概览 |
| [QUICKSTART.md](QUICKSTART.md) | 5分钟快速开始 |
| [TECHNICAL_GUIDE.md](TECHNICAL_GUIDE.md) | **完整技术文档** |
| [docs/PRODUCTION.md](docs/PRODUCTION.md) | 生产部署指南 |
| [docs/API.md](docs/API.md) | API接口文档 |

---

## 🎯 性能基准

- **探测延迟**: ~500ms/节点
- **DNS响应**: <10ms
- **API响应**: <100ms (p95)
- **内存占用**: 50MB + 1MB/100节点
- **CPU占用**: <5% 稳态

---

## 🔄 常用操作

### 添加CDN节点
```bash
vim config/cdn_nodes.yaml
docker-compose restart probe dns
```

### 调整探测频率
```yaml
# config/cdn_nodes.yaml
probe_config:
  interval_seconds: 60
```

### 更新密码
```bash
vim .env
docker-compose up -d
```

### 备份数据
```bash
docker-compose exec grafana \
  tar -czf /backup/grafana.tar.gz /var/lib/grafana
```

---

**提示**: 完整文档请参考 [TECHNICAL_GUIDE.md](TECHNICAL_GUIDE.md)
