# 部署指南

## 生产环境部署

### 1. 服务器要求

- **操作系统**: Linux (Ubuntu 20.04+ / CentOS 7+)
- **内存**: 2GB+
- **磁盘**: 10GB+
- **Go 版本**: 1.21+

### 2. 环境准备

#### 安装 Go

```bash
# Ubuntu/Debian
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

#### 安装 MySQL

```bash
# Ubuntu
sudo apt update
sudo apt install mysql-server

# 配置 MySQL
sudo mysql_secure_installation

# 创建数据库
mysql -u root -p
CREATE DATABASE flower_shop CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

#### 安装 Redis

```bash
# Ubuntu
sudo apt install redis-server

# 启动 Redis
sudo systemctl start redis
sudo systemctl enable redis

# 测试 Redis
redis-cli ping
```

### 3. 部署应用

#### 方式一：直接部署

```bash
# 1. 克隆代码
git clone <repository-url>
cd flower-shop-backend

# 2. 安装依赖
go mod download

# 3. 修改配置文件
vim configs/config.yaml
# 修改数据库密码、Redis 密码等敏感信息

# 4. 编译
go build -o flower-shop-backend ./cmd/main.go

# 5. 创建日志目录
mkdir -p logs

# 6. 运行
./flower-shop-backend
```

#### 方式二：使用 Systemd 管理

```bash
# 1. 创建服务文件
sudo vim /etc/systemd/system/flower-shop.service

# 2. 添加以下内容
[Unit]
Description=Flower Shop Backend API
After=network.target mysql.service redis.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/flower-shop-backend
ExecStart=/opt/flower-shop-backend/flower-shop-backend
Restart=on-failure
RestartSec=5
Environment="GO_ENV=production"

[Install]
WantedBy=multi-user.target

# 3. 启动服务
sudo systemctl daemon-reload
sudo systemctl start flower-shop
sudo systemctl enable flower-shop

# 4. 查看状态
sudo systemctl status flower-shop

# 5. 查看日志
sudo journalctl -u flower-shop -f
```

#### 方式三：Docker 部署

```bash
# 1. 安装 Docker
curl -fsSL https://get.docker.com | sh

# 2. 安装 Docker Compose
sudo apt install docker-compose

# 3. 启动所有服务
cd docker
docker-compose up -d

# 4. 查看日志
docker-compose logs -f

# 5. 停止服务
docker-compose down
```

### 4. 配置 Nginx 反向代理

```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 5. 配置 HTTPS

```bash
# 使用 Let's Encrypt 免费证书
sudo apt install certbot python3-certbot-nginx

sudo certbot --nginx -d api.yourdomain.com
```

### 6. 环境变量配置

生产环境建议使用环境变量覆盖配置：

```bash
export SERVER_PORT=8080
export DATABASE_HOST=localhost
export DATABASE_PORT=3306
export DATABASE_USER=root
export DATABASE_PASSWORD=your_password
export DATABASE_DBNAME=flower_shop
export REDIS_HOST=localhost
export REDIS_PORT=6379
export JWT_SECRET=your-secret-key
```

### 7. 安全建议

1. **修改默认配置**
   - 修改数据库密码
   - 修改 Redis 密码
   - 修改 JWT 密钥

2. **防火墙配置**
```bash
# 只开放必要端口
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

3. **数据库安全**
   - 限制数据库访问 IP
   - 使用独立数据库用户
   - 定期备份数据

4. **Redis 安全**
   - 设置密码
   - 绑定内网 IP
   - 禁用危险命令

### 8. 监控和日志

#### 日志轮转

创建 `/etc/logrotate.d/flower-shop`:

```
/opt/flower-shop-backend/logs/*.log {
    daily
    rotate 7
    compress
    delaycompress
    notifempty
    create 0640 www-data www-data
    sharedscripts
    postrotate
        systemctl reload flower-shop
    endscript
}
```

#### 性能监控

建议使用以下工具：
- **Prometheus + Grafana**: 监控系统指标
- **ELK Stack**: 日志分析
- **SkyWalking**: 链路追踪

### 9. 备份策略

#### 数据库备份

```bash
#!/bin/bash
# backup.sh

BACKUP_DIR="/backup/mysql"
DATE=$(date +%Y%m%d_%H%M%S)
DB_NAME="flower_shop"

mkdir -p $BACKUP_DIR

mysqldump -u root -p'your_password' $DB_NAME > $BACKUP_DIR/${DB_NAME}_${DATE}.sql

# 保留最近 7 天的备份
find $BACKUP_DIR -name "*.sql" -mtime +7 -delete
```

#### 定时备份

```bash
# 添加到 crontab
0 2 * * * /path/to/backup.sh
```

### 10. 故障排查

#### 应用无法启动

```bash
# 检查日志
journalctl -u flower-shop -n 100

# 检查端口占用
netstat -tlnp | grep 8080

# 检查配置文件
./flower-shop-backend --config configs/config.yaml
```

#### 数据库连接失败

```bash
# 检查 MySQL 服务
systemctl status mysql

# 测试连接
mysql -h localhost -u root -p

# 检查防火墙
ufw status
```

#### Redis 连接失败

```bash
# 检查 Redis 服务
systemctl status redis

# 测试连接
redis-cli ping

# 检查配置文件
cat /etc/redis/redis.conf | grep bind
```

### 11. 性能优化

#### Go 运行时优化

```bash
# 设置 GOMAXPROCS
export GOMAXPROCS=4
```

#### 数据库优化

```sql
-- 添加索引
CREATE INDEX idx_user_openid ON users(openid);
CREATE INDEX idx_order_user_id ON orders(user_id);
CREATE INDEX idx_product_category ON products(category_id);
```

#### Redis 缓存优化

```bash
# 设置最大内存
redis-cli CONFIG SET maxmemory 512mb
redis-cli CONFIG SET maxmemory-policy allkeys-lru
```

## 开发环境部署

详见 README.md 中的快速开始部分。
