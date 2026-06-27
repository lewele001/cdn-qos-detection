# 快速开始指南

## 🚀 5分钟快速部署

### 步骤1: 配置CDN节点

编辑 `config/cdn_nodes.yaml`，添加你的CDN节点:

```yaml
cdn_providers:
  - name: your-cdn-provider
    nodes:
      - name: node-1
        endpoint: https://your-cdn.com
        ip: 1.2.3.4
        region: us-east
        test_file_url: https://your-cdn.com/test.bin
        dns_servers: ["8.8.8.8"]
        weight: 100
        enabled: true
```

### 步骤2: 启动服务

```bash
# 方式1: 使用快速启动脚本
./scripts/quickstart.sh

# 方式2: 手动启动
docker-compose up -d
```

### 步骤3: 访问监控面板

打开浏览器访问:
- **Grafana仪表板**: http://localhost:3000 (用户名/密码: admin/admin)
- **Prometheus**: http://localhost:9090
- **探测指标**: http://localhost:8080/metrics
- **状态API**: http://localhost:8080/status

### 步骤4: 测试DNS调度

从另一台机器测试DNS解析:

```bash
# 使用dig测试
dig @<your-server-ip> cdn.example.com

# 使用nslookup测试
nslookup cdn.example.com <your-server-ip>
```

## 📊 查看实时质量数据

### 命令行查看

```bash
# 查看实时质量分数
curl http://localhost:8080/status | jq

# 查看Prometheus指标
curl http://localhost:8080/metrics | grep cdn_quality_score

# 实时日志
docker-compose logs -f probe
```

### Grafana仪表板

访问 http://localhost:3000 查看:
1. 总体质量分数趋势
2. HTTP/TCP/DNS延迟对比
3. 各节点带宽表现
4. 可用性统计

## 🔧 常用命令

```bash
# 查看服务状态
docker-compose ps

# 重启探测服务
docker-compose restart probe

# 查看探测日志
docker-compose logs probe

# 验证所有服务
./scripts/verify.sh

# 停止所有服务
docker-compose down

# 完全清理(包括数据)
docker-compose down -v
```

## ⚙️ 调整探测频率

编辑 `config/cdn_nodes.yaml`:

```yaml
probe_config:
  interval_seconds: 30      # 每30秒探测一次
  timeout_seconds: 10       # 10秒超时
  concurrent_probes: 10     # 同时探测10个节点
```

重启服务生效:
```bash
docker-compose restart probe
```

## 🌍 配置自定义域名

编辑 `config/cdn_nodes.yaml`:

```yaml
dns_config:
  domain: "cdn.yourcompany.com"  # 改为你的域名
  default_ttl: 60                # DNS缓存时间(秒)
  min_quality_score: 50.0        # 最低质量分数阈值
```

配置域名DNS记录，将 `cdn.yourcompany.com` 指向你的服务器IP。

## 📈 添加更多CDN节点

只需在配置文件中添加更多节点:

```yaml
cdn_providers:
  - name: cloudflare
    nodes:
      - name: cf-us-1
        endpoint: https://...
        ...
      - name: cf-eu-1      # 添加新节点
        endpoint: https://...
        ...
  - name: akamai          # 添加新供应商
    nodes:
      - name: akamai-1
        ...
```

重启服务即可:
```bash
docker-compose restart probe dns
```

## 🚨 告警配置(可选)

在 `deployment/prometheus.yml` 中配置Alertmanager:

```yaml
alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

添加告警规则文件 `deployment/alerts.yml`:

```yaml
groups:
  - name: cdn_alerts
    rules:
      - alert: CDNNodeDown
        expr: cdn_http_availability == 0
        for: 5m
        annotations:
          summary: "CDN节点 {{ $labels.node }} 不可用"
```

## 🐛 故障排查

### 探测服务启动失败
```bash
# 检查日志
docker-compose logs probe

# 验证配置文件
cat config/cdn_nodes.yaml

# 重新构建
docker-compose build probe
docker-compose up -d probe
```

### DNS服务无响应
```bash
# 检查端口占用
sudo netstat -tulpn | grep :53

# 查看DNS服务日志
docker-compose logs dns

# 测试本地DNS
dig @127.0.0.1 cdn.example.com
```

### 指标不更新
```bash
# 检查Prometheus抓取状态
curl http://localhost:9090/api/v1/targets

# 手动访问指标端点
curl http://localhost:8080/metrics

# 重启Prometheus
docker-compose restart prometheus
```

## 📚 进一步阅读

- [完整API文档](docs/API.md)
- [架构设计文档](docs/ARCHITECTURE.md)
- [生产部署指南](docs/DEPLOYMENT.md)
- [项目总结](PROJECT_SUMMARY.md)

## 💡 最佳实践

1. **多地域部署**: 在不同地理位置部署探测器以获得准确延迟
2. **定期备份**: 备份Grafana仪表板和VictoriaMetrics数据
3. **监控监控器**: 设置Prometheus自身的监控
4. **安全加固**: 生产环境启用认证和HTTPS
5. **资源限制**: 使用Docker资源限制防止资源耗尽

## 🎯 下一步

1. ✅ 部署并验证基础功能
2. ⏭ 根据你的CDN配置添加节点
3. ⏭ 调整探测频率和评分权重
4. ⏭ 设置Grafana告警
5. ⏭ 生产环境安全加固

---

**遇到问题?** 查看 [故障排查](#-故障排查) 部分或运行 `./scripts/verify.sh`
