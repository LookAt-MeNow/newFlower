# 花卉销售系统后端

基于 Go + Gin 框架的微信小程序花卉销售系统后端 API。

## 技术栈

- **Web 框架**: Gin
- **数据库**: MySQL 8.0
- **ORM**: GORM
- **缓存**: Redis
- **认证**: JWT
- **日志**: Logrus
- **配置**: Viper
- **支付**: 微信支付

## 项目结构

```
flower-shop-backend/
├── cmd/                  # 应用程序入口
│   └── main.go
├── configs/              # 配置文件
│   ├── config.go
│   └── config.yaml
├── internal/             # 内部包
│   ├── handler/          # HTTP 处理器
│   │   ├── user_handler.go
│   │   ├── product_handler.go
│   │   ├── cart_handler.go
│   │   └── order_handler.go
│   ├── service/          # 业务逻辑层
│   │   ├── user_service.go
│   │   ├── product_service.go
│   │   ├── cart_service.go
│   │   └── order_service.go
│   ├── repository/       # 数据访问层
│   │   ├── user_repository.go
│   │   ├── product_repository.go
│   │   ├── cart_repository.go
│   │   └── order_repository.go
│   ├── model/            # 数据模型
│   │   ├── user.go
│   │   ├── product.go
│   │   ├── cart.go
│   │   ├── order.go
│   │   └── role.go
│   ├── middleware/       # 中间件
│   │   └── auth.go
│   └── router/           # 路由配置
│       └── router.go
├── pkg/                  # 公共包
│   ├── util/             # 工具函数
│   │   ├── jwt.go
│   │   ├── response.go
│   │   └── logger.go
│   ├── redis/            # Redis 封装
│   │   └── redis.go
│   ├── wechat/           # 微信支付
│   │   └── payment.go
│   └── database/         # 数据库连接
│       └── database.go
├── docker/               # Docker 配置
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── init.sql
└── docs/                 # 文档
```

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 8.0+
- Redis 7.0+

### 本地开发

1. **克隆项目**
```bash
git clone <repository-url>
cd flower-shop-backend
```

2. **安装依赖**
```bash
go mod download
```

3. **配置数据库**
```bash
# 创建 MySQL 数据库
mysql -u root -p
CREATE DATABASE flower_shop CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

4. **修改配置文件**
编辑 `configs/config.yaml`:
```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: your_password
  dbname: flower_shop

redis:
  host: localhost
  port: 6379
```

5. **启动服务**
```bash
go run cmd/main.go
```

### Docker 部署

```bash
# 启动所有服务
cd docker
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

## API 文档

### 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 认证接口

#### 微信登录
```
POST /api/v1/auth/login
Content-Type: application/json

{
  "code": "微信登录授权码"
}

Response:
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "JWT 令牌",
    "user": {
      "id": 1,
      "nickname": "用户昵称",
      "avatarUrl": "头像 URL"
    }
  }
}
```

#### 微信注册
```
POST /api/v1/auth/register
Content-Type: application/json

{
  "code": "微信登录授权码",
  "nickname": "用户昵称",
  "avatar": "头像 URL",
  "phone": "13800138000",
  "verifyCode": "123456"
}
```

### 用户接口

所有用户接口需要在 Header 中携带 `Authorization: Bearer <token>`

#### 获取用户信息
```
GET /api/v1/user/profile
```

#### 更新用户信息
```
PUT /api/v1/user/profile
Content-Type: application/json

{
  "nickname": "新昵称",
  "avatar": "新头像 URL",
  "gender": 1,
  "birthday": "1990-01-01"
}
```

#### 绑定手机号
```
POST /api/v1/user/bind-phone
Content-Type: application/json

{
  "phone": "13800138000",
  "code": "123456"
}
```

### 收货地址

#### 获取地址列表
```
GET /api/v1/user/addresses
```

#### 创建地址
```
POST /api/v1/user/addresses
Content-Type: application/json

{
  "contactName": "张三",
  "phone": "13800138000",
  "province": "广东省",
  "city": "深圳市",
  "district": "南山区",
  "detail": "科技园 XXX 栋",
  "isDefault": 1
}
```

#### 更新地址
```
PUT /api/v1/user/addresses/:id
```

#### 删除地址
```
DELETE /api/v1/user/addresses/:id
```

### 商品接口

#### 获取分类列表
```
GET /api/v1/products/categories
```

#### 获取商品列表
```
GET /api/v1/products?categoryId=1&keyword=玫瑰&page=1&pageSize=10
```

#### 获取商品详情
```
GET /api/v1/products/:id
```

#### 获取热销商品
```
GET /api/v1/products/hot?limit=10
```

### 购物车

#### 获取购物车
```
GET /api/v1/cart
```

#### 添加到购物车
```
POST /api/v1/cart
Content-Type: application/json

{
  "productId": 1,
  "quantity": 2
}
```

#### 更新数量
```
PUT /api/v1/cart/quantity?productId=1
Content-Type: application/json

{
  "quantity": 5
}
```

#### 移除商品
```
DELETE /api/v1/cart/:productId
```

#### 清空购物车
```
POST /api/v1/cart/clear
```

### 订单接口

#### 创建订单
```
POST /api/v1/orders
Content-Type: application/json

{
  "addressId": 1,
  "productItems": [
    {
      "productId": 1,
      "quantity": 2
    }
  ],
  "postscript": "请小心包装"
}
```

#### 获取订单列表
```
GET /api/v1/orders?status=0&page=1&pageSize=10
```

#### 获取订单详情
```
GET /api/v1/orders/:id
```

#### 支付订单
```
POST /api/v1/orders/:orderNo/pay

Response:
{
  "code": 0,
  "data": {
    "appId": "wx1234567890",
    "timeStamp": "1234567890",
    "nonceStr": "abcdefg",
    "package": "prepay_id=xxx",
    "signType": "MD5",
    "paySign": "xxx"
  }
}
```

#### 取消订单
```
POST /api/v1/orders/:orderNo/cancel
Content-Type: application/json

{
  "reason": "不想要了"
}
```

#### 确认收货
```
POST /api/v1/orders/:orderNo/confirm
```

### 管理员接口

所有管理员接口需要 JWT 认证且用户角色为 admin

#### 商品管理

##### 创建商品
```
POST /api/v1/admin/products
Content-Type: application/json

{
  "name": "新品玫瑰",
  "sn": "ROSE-002",
  "categoryId": 1,
  "price": 128.00,
  "marketPrice": 158.00,
  "stock": 200,
  "unit": "束",
  "image": "rose2.jpg",
  "description": "新品上市"
}
```

##### 更新商品
```
PUT /api/v1/admin/products/:id
```

##### 删除商品
```
DELETE /api/v1/admin/products/:id
```

##### 上下架商品
```
POST /api/v1/admin/products/:id/toggle
```

#### 订单管理

##### 获取所有订单
```
GET /api/v1/admin/orders?status=1&page=1&pageSize=10
```

##### 发货
```
POST /api/v1/admin/orders/:orderNo/ship
Content-Type: application/json

{
  "expressCompany": "顺丰速运",
  "expressNo": "SF123456789"
}
```

#### 数据统计

##### 订单统计
```
GET /api/v1/admin/stats/orders?startTime=2024-01-01&endTime=2024-12-31
```

## 数据库设计

### 主要数据表

- `users` - 用户表
- `addresses` - 收货地址表
- `categories` - 商品分类表
- `products` - 商品表
- `carts` - 购物车表
- `orders` - 订单表
- `order_items` - 订单商品表
- `roles` - 角色表
- `permissions` - 权限表

## 注意事项

1. **微信支付配置**: 需要在 `config.yaml` 中配置正确的微信支付参数
2. **JWT 密钥**: 建议在生产环境修改默认的 JWT 密钥
3. **数据库连接**: 确保数据库用户有足够权限
4. **Redis 缓存**: 用于提升性能，可选配置
5. **HTTPS**: 生产环境建议使用 HTTPS

## 开发计划

- [ ] 完善微信支付回调处理
- [ ] 添加短信验证码服务
- [ ] 实现评价系统
- [ ] 添加优惠券功能
- [ ] 实现库存预警
- [ ] 添加操作日志
- [ ] 完善单元测试

## License

MIT
