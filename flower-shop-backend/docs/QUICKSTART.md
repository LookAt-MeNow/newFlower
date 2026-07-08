# 快速开始指南

## 项目概述

这是一个基于 Go + Gin 框架的微信小程序花卉销售系统后端 API，包含完整的用户管理、商品管理、购物车、订单处理和微信支付功能。

## 技术架构

- **后端框架**: Gin
- **数据库**: MySQL 8.0
- **ORM**: GORM
- **缓存**: Redis
- **认证**: JWT
- **支付**: 微信支付
- **日志**: Logrus
- **配置**: Viper

## 目录结构

```
flower-shop-backend/
├── cmd/                    # 应用入口
│   └── main.go            # 主程序
├── configs/               # 配置文件
│   ├── config.go         # 配置结构
│   └── config.yaml       # 配置内容
├── internal/              # 内部包
│   ├── handler/          # HTTP 处理器
│   ├── service/          # 业务逻辑
│   ├── repository/       # 数据访问
│   ├── model/            # 数据模型
│   ├── middleware/       # 中间件
│   └── router/           # 路由配置
├── pkg/                   # 公共包
│   ├── util/             # 工具函数
│   ├── redis/            # Redis 封装
│   ├── wechat/           # 微信支付
│   └── database/         # 数据库
├── docker/                # Docker 配置
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── init.sql
└── docs/                  # 文档
    ├── API.md            # API 文档
    ├── DEPLOYMENT.md     # 部署文档
    └── QUICKSTART.md     # 快速开始
```

## 环境准备

### 必需软件

1. **Go 1.21+**
   ```bash
   go version
   ```

2. **MySQL 8.0+**
   ```bash
   mysql --version
   ```

3. **Redis 7.0+**
   ```bash
   redis-cli --version
   ```

### 安装依赖

```bash
cd flower-shop-backend
go mod download
```

## 配置数据库

```bash
# 登录 MySQL
mysql -u root -p

# 创建数据库
CREATE DATABASE flower_shop CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 退出
EXIT;
```

## 修改配置

编辑 `configs/config.yaml`:

```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 3306
  user: root
  password: 你的密码  # 修改这里
  dbname: flower_shop

redis:
  host: localhost
  port: 6379
  password: ""

jwt:
  secret: your-secret-key  # 建议修改

wechat:
  appid: your-appid        # 微信 AppID
  secret: your-secret      # 微信 AppSecret
  mchId: your-mch-id       # 商户号
  apiKey: your-api-key     # API 密钥
```

## 启动服务

### 方式一：直接运行

```bash
go run cmd/main.go
```

### 方式二：使用 Makefile

```bash
# 运行
make run

# 构建
make build

# 测试
make test
```

### 方式三：Docker 一键启动

```bash
cd docker
docker-compose up -d
```

## 验证服务

```bash
# 健康检查
curl http://localhost:8080/health

# 获取分类
curl http://localhost:8080/api/v1/products/categories
```

## 测试 API

### 1. 创建测试用户

使用微信登录接口（需要真实的微信 code）：

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"code": "test_code"}'
```

### 2. 获取商品列表

```bash
curl http://localhost:8080/api/v1/products
```

### 3. 使用 Postman 测试

导入 `docs/API.md` 中的接口定义进行完整测试。

## 数据库初始化

```bash
# 执行初始化脚本
mysql -u root -p flower_shop < docker/init.sql
```

## 常见问题

### 1. 数据库连接失败

- 检查 MySQL 服务是否启动
- 确认配置文件中数据库密码正确
- 检查数据库是否存在

### 2. Redis 连接失败

- 检查 Redis 服务是否启动
- 确认端口 6379 未被占用

### 3. 依赖下载失败

```bash
# 使用国内镜像
export GOPROXY=https://goproxy.cn,direct
go mod download
```

### 4. 端口被占用

```bash
# 修改 configs/config.yaml 中的 port
# 或停止占用 8080 端口的服务
netstat -ano | findstr :8080
```

## 下一步

1. 阅读 [API 文档](API.md) 了解完整接口
2. 阅读 [部署文档](DEPLOYMENT.md) 进行生产部署
3. 配置微信支付（需要真实的微信商户信息）
4. 开发微信小程序前端

## 开发建议

1. **代码规范**: 使用 `go fmt` 格式化代码
2. **日志查看**: 日志输出到控制台，生产环境改为文件
3. **调试模式**: 开发时设置 `mode: debug`，生产时改为 `release`
4. **数据库迁移**: 使用 GORM 的 AutoMigrate 自动创建表结构
5. **缓存策略**: Redis 用于缓存热点数据，提升性能

## 技术支持

如有问题，请查看：
- [API 文档](API.md)
- [部署文档](DEPLOYMENT.md)
- 项目 README.md
