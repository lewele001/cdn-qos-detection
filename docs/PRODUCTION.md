# 生产环境部署指南

## 目录
- [部署前准备](#部署前准备)
- [安全加固](#安全加固)
- [部署步骤](#部署步骤)
- [监控和告警](#监控和告警)
- [备份和恢复](#备份和恢复)
- [故障排查](#故障排查)
- [性能优化](#性能优化)

## 部署前准备

### 系统要求

**最低配置**:
- CPU: 4 cores
- Memory: 8GB RAM
- Disk: 100GB SSD
- OS: Ubuntu 20.04 LTS / CentOS 8 / RHEL 8

**推荐配置**:
- CPU: 8+ cores
- Memory: 16GB+ RAM
- Disk: 500GB SSD (生产数据)
- OS: Ubuntu 22.04 LTS / Rocky Linux 9

### 软件依赖

```bash
# Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.23.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Git (if deploying from repo)
sudo apt-get install git -y
```

### 网络要求

开放以下端口:
- `8080/tcp` - Probe API (内网)
- `53/udp` - DNS服务 (公网/内网)
- `9090/tcp` - Prometheus (内网)
- `3000/tcp` - Grafana (内网或VPN)
- `8428/tcp` - VictoriaMetrics (内网)
- `9093/tcp` - Alertmanager (内网)

## 安全加固

### 1. 密码管理

**强制要求**:
```bash
# 生成强密码
openssl rand -base64 32

# 编辑 .env 文件
vim .env
```

必须修改:
- `API_PASSWORD` - API认证密码
- `GRAFANA_PASSWORD` - Grafana管理员密码
- `REDIS_PASSWORD` - Redis密码(如使用)

### 2. HTTPS配置

**使用Nginx反向代理**:

```nginx
# /etc/nginx/sites-available/cdn-monitor

upstream grafana {
    server localhost:3000;
}

upstream prometheus {
    server localhost:9090;
}

server {
    listen 443 ssl http2;
    server_name grafana.example.com;

    ssl_certificate /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/example.com/privkey.pem;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    location / {
        proxy_pass http://grafana;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 3. 防火墙配置

```bash
# UFW (Ubuntu)
sudo ufw allow 53/udp
sudo ufw allow 443/tcp
sudo ufw allow from <your_office_ip> to any port 3000
sudo ufw enable

# Firewalld (CentOS/RHEL)
sudo firewall-cmd --permanent --add-port=53/udp
sudo firewall-cmd --permanent --add-port=443/tcp
sudo firewall-cmd --reload
```

### 4. Docker安全

```yaml
# docker-compose.prod.yml 已包含:
security_opt:
  - no-new-privileges:true
read_only: true
tmpfs:
  - /tmp
```

### 5. 日志审计

```bash
# 启用Docker日志
cat > /etc/docker/daemon.json <<EOF
{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  }
}
EOF

sudo systemctl restart docker
```

## 部署步骤

### 1. 克隆代码

```bash
git clone https://github.com/yourusername/cdn-quality-monitor.git
cd cdn-quality-monitor
```

### 2. 配置环境变量

```bash
# 复制配置模板
cp .env.example .env

# 编辑配置
vim .env

# 设置强密码
API_PASSWORD=$(openssl rand -base64 32)
GRAFANA_PASSWORD=$(openssl rand -base64 32)
```

### 3. 配置CDN节点

```bash
vim config/cdn_nodes.yaml
```

添加你的实际CDN节点配置。

### 4. 执行部署

```bash
# 使用部署脚本
./scripts/deploy-prod.sh

# 或手动部署
docker-compose -f docker-compose.prod.yml up -d
```

### 5. 验证部署

```bash
# 运行验证脚本
./scripts/verify.sh

# 手动检查
curl http://localhost:8080/health
curl http://localhost:9090/-/healthy
curl http://localhost:3000/api/health
```

## 监控和告警

### 配置Alertmanager

编辑 `deployment/alertmanager.yml`:

```yaml
global:
  smtp_from: alerts@example.com
  smtp_smarthost: smtp.gmail.com:587
  smtp_auth_username: alerts@example.com
  smtp_auth_password: your_app_password
```

### 配置Slack通知 (可选)

```yaml
receivers:
  - name: 'slack'
    slack_configs:
      - api_url: 'https://hooks.slack.com/services/YOUR/WEBHOOK/URL'
        channel: '#cdn-alerts'
```

### 测试告警

```bash
# 手动触发测试告警
curl -X POST http://localhost:9093/api/v1/alerts -d '[{
  "labels": {
    "alertname": "TestAlert",
    "severity": "warning"
  },
  "annotations": {
    "summary": "This is a test alert"
  }
}]'
```

## 备份和恢复

### 自动备份脚本

```bash
#!/bin/bash
# /usr/local/bin/cdn-monitor-backup.sh

BACKUP_DIR="/backup/cdn-monitor"
DATE=$(date +%Y%m%d_%H%M%S)

# 备份配置
tar -czf ${BACKUP_DIR}/config_${DATE}.tar.gz config/

# 备份Grafana数据
docker-compose -f docker-compose.prod.yml exec -T grafana \
  tar -czf /var/lib/grafana/backup_${DATE}.tar.gz /var/lib/grafana/dashboards

# 备份Prometheus数据
tar -czf ${BACKUP_DIR}/prometheus_${DATE}.tar.gz \
  /var/lib/docker/volumes/qms_prometheus-data/

# 保留最近30天的备份
find ${BACKUP_DIR} -name "*.tar.gz" -mtime +30 -delete
```

### 配置Cron任务

```bash
# 每天凌晨2点备份
0 2 * * * /usr/local/bin/cdn-monitor-backup.sh
```

### 恢复备份

```bash
# 停止服务
docker-compose -f docker-compose.prod.yml down

# 恢复配置
tar -xzf /backup/cdn-monitor/config_20260625_020000.tar.gz

# 恢复数据卷
# ... (根据实际情况恢复)

# 启动服务
docker-compose -f docker-compose.prod.yml up -d
```

## 故障排查

### 服务无法启动

```bash
# 查看日志
docker-compose -f docker-compose.prod.yml logs probe
docker-compose -f docker-compose.prod.yml logs dns

# 检查端口占用
sudo netstat -tulpn | grep -E '8080|53|9090'

# 检查磁盘空间
df -h
```

### 探测失败

```bash
# 检查探测日志
docker-compose logs -f probe | grep ERROR

# 手动测试CDN节点
curl -v https://your-cdn-endpoint.com

# 检查DNS解析
dig @8.8.8.8 your-cdn.com
```

### 内存不足

```bash
# 检查容器资源使用
docker stats

# 调整资源限制
# 编辑 docker-compose.prod.yml
vim docker-compose.prod.yml
# 增加 memory limits

docker-compose -f docker-compose.prod.yml up -d
```

### Prometheus数据过大

```bash
# 检查数据大小
du -sh /var/lib/docker/volumes/qms_prometheus-data/

# 减少保留时间
# 编辑 .env
PROMETHEUS_RETENTION=7d

# 重启Prometheus
docker-compose -f docker-compose.prod.yml restart prometheus
```

## 性能优化

### 1. 探测优化

```yaml
# config/cdn_nodes.yaml
probe_config:
  interval_seconds: 60  # 减少探测频率
  concurrent_probes: 20  # 增加并发数
  timeout_seconds: 15    # 增加超时时间
```

### 2. Prometheus优化

```yaml
# deployment/prometheus.yml
global:
  scrape_interval: 30s      # 增加抓取间隔
  evaluation_interval: 30s
```

### 3. VictoriaMetrics优化

```bash
# 在 docker-compose.prod.yml 中添加
command:
  - '--retentionPeriod=8w'  # 减少保留时间
  - '--dedup.minScrapeInterval=30s'
```

### 4. 系统调优

```bash
# 增加文件描述符限制
echo "* soft nofile 65536" >> /etc/security/limits.conf
echo "* hard nofile 65536" >> /etc/security/limits.conf

# 优化网络参数
cat >> /etc/sysctl.conf <<EOF
net.core.somaxconn = 1024
net.ipv4.tcp_max_syn_backlog = 2048
net.ipv4.ip_local_port_range = 10000 65000
EOF

sysctl -p
```

## 高可用部署

### 多实例部署

```yaml
# docker-compose.prod.yml
probe:
  deploy:
    replicas: 3
    
dns:
  deploy:
    replicas: 5
```

### 负载均衡

使用Nginx或HAProxy:

```nginx
upstream dns_servers {
    server dns1.example.com:53;
    server dns2.example.com:53;
    server dns3.example.com:53;
}
```

### 异地多活

在多个区域部署探测器:
- 美国东部
- 欧洲西部
- 亚太地区

中央化指标存储:
- 所有探测器 remote_write 到中心VictoriaMetrics
- 统一Grafana查看全局数据

## 维护窗口

### 滚动更新

```bash
# 更新镜像
docker-compose -f docker-compose.prod.yml pull

# 逐个重启服务
docker-compose -f docker-compose.prod.yml up -d --no-deps probe
sleep 30
docker-compose -f docker-compose.prod.yml up -d --no-deps dns
```

### 配置热更新

```bash
# 更新CDN节点配置
vim config/cdn_nodes.yaml

# 重启探测服务(无需重启整个栈)
docker-compose -f docker-compose.prod.yml restart probe dns
```

## 安全检查清单

部署前检查:

- [ ] 所有默认密码已修改
- [ ] HTTPS已配置
- [ ] 防火墙规则已设置
- [ ] 日志轮转已配置
- [ ] 备份任务已设置
- [ ] 告警通知已测试
- [ ] 资源限制已配置
- [ ] 安全扫描已完成
- [ ] 文档已更新
- [ ] 运维团队已培训

## 合规性

### GDPR考虑

- 不存储个人身份信息(PII)
- 日志数据最多保留30天
- 提供数据导出功能

### 审计日志

```bash
# 启用Docker audit日志
sudo auditctl -w /usr/bin/docker -k docker
sudo auditctl -w /var/lib/docker -k docker
```

## 支持和联系

- 文档: `docs/`
- Issue追踪: GitHub Issues
- 紧急联系: ops@example.com

---

**记住**: 安全第一，定期更新，持续监控！
