# 🌸 花语坊 (Flower Shop) — 花卉销售系统 项目总文档

> **版本**: v1.0.0  
> **最后更新**: 2026-07-08  
> **项目类型**: 微信小程序花卉电商平台（前后端分离）

---

## 目录

1. [项目概述](#1-项目概述)
2. [总体架构](#2-总体架构)
3. [技术栈](#3-技术栈)
4. [目录结构](#4-目录结构)
5. [分层架构设计](#5-分层架构设计)
6. [数据模型与ER图](#6-数据模型与er图)
7. [API 接口文档](#7-api-接口文档)
8. [认证与权限体系](#8-认证与权限体系)
9. [缓存策略](#9-缓存策略)
10. [订单状态机](#10-订单状态机)
11. [Docker 部署流程](#11-docker-部署流程)
12. [生产环境部署](#12-生产环境部署)

---

## 1. 项目概述

花语坊是一个基于 **Go + Vue3** 的微信小程序花卉销售电商平台，采用前后端分离架构。后端提供 RESTful API 服务，前端包含 **用户端（C端）** 和 **管理端（Admin）** 两个子系统。

### 核心功能模块

| 模块 | 用户端 | 管理端 |
|------|--------|--------|
| 认证 | 微信登录/注册 | — |
| 商品 | 分类浏览、搜索、热销排行 | 商品CRUD、上下架 |
| 购物车 | 添加/删除/修改数量/清空 | — |
| 订单 | 创建/支付/取消/确认收货 | 订单管理/发货 |
| 地址 | 收货地址管理 | — |
| 用户 | 个人信息/绑定手机号 | 用户管理 |
| 统计 | — | 订单统计/数据概览 |
| 支付 | 微信支付 | — |

---

## 2. 总体架构

### 2.1 系统架构图

```mermaid
graph TB
    subgraph "客户端层"
        A[微信小程序 / H5]
        B[管理后台 SPA]
    end

    subgraph "网关层"
        C[Nginx 反向代理 / HTTPS]
    end

    subgraph "应用层 :8080"
        D[Gin HTTP Server]
        E[中间件链<br/>CORS → JWT认证 → Admin授权]
        F[Handler 层<br/>请求处理/参数校验]
        G[Service 层<br/>业务逻辑/事务编排]
        H[Repository 层<br/>数据访问/缓存]
    end

    subgraph "基础设施层"
        I[(MySQL 8.0<br/>:3306)]
        J[(Redis 7<br/>:6379)]
    end

    subgraph "外部服务"
        K[微信开放平台<br/>登录认证]
        L[微信支付<br/>统一下单/回调]
    end

    A --> C
    B --> C
    C --> D
    D --> E --> F --> G --> H
    H --> I
    H --> J
    G --> K
    G --> L

    style A fill:#e1f5e1
    style B fill:#e1f5e1
    style C fill:#fff3cd
    style D fill:#d1ecf1
    style I fill:#f8d7da
    style J fill:#f8d7da
    style K fill:#e2e3f1
    style L fill:#e2e3f1
```

### 2.2 请求处理流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Nginx as Nginx
    participant Gin as Gin Router
    participant MW as 中间件
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as MySQL
    participant Cache as Redis

    Client->>Nginx: HTTP Request (Bearer Token)
    Nginx->>Gin: 反向代理
    Gin->>MW: CORS 处理
    MW->>MW: JWT Token 验证
    MW->>MW: 角色权限检查
    MW->>H: 路由分发
    H->>H: 参数绑定与校验
    H->>S: 调用业务逻辑
    S->>R: 数据操作请求
    R->>Cache: 查询缓存
    alt 缓存命中
        Cache-->>R: 返回缓存数据
    else 缓存未命中
        R->>DB: SQL 查询
        DB-->>R: 返回数据
        R->>Cache: 写入缓存
    end
    R-->>S: 返回数据
    S-->>H: 返回结果
    H-->>Client: JSON 响应 {code, message, data}
```

### 2.3 前后端架构

```mermaid
graph LR
    subgraph "前端 flower-shop-frontend"
        V[Vue 3 + Vite]
        R2[Vue Router]
        P[Pinia Store]
        A2[Axios HTTP]
        E[Element Plus UI]
    end

    subgraph "后端 flower-shop-backend"
        G2[Gin Framework]
        GORM[GORM ORM]
        JWT[JWT Auth]
        LOG[Logrus Logger]
        VIP[Viper Config]
    end

    V --> R2 --> P --> A2
    A2 -->|REST API :8080| G2
    G2 --> JWT
    G2 --> GORM --> MySQL
    G2 --> Redis
    G2 --> LOG
    VIP --> G2

    style V fill:#42b883
    style E fill:#409eff
    style G2 fill:#00add8
    style GORM fill:#00add8
```

---

## 3. 技术栈

### 后端

| 技术 | 版本 | 用途 |
|------|------|------|
| **Go** | 1.21+ | 编程语言 |
| **Gin** | v1.9.1 | HTTP Web 框架 |
| **GORM** | v1.25.5 | ORM 数据库操作 |
| **go-redis** | v9.2.1 | Redis 客户端 |
| **golang-jwt** | v5.0.0 | JWT Token 签发与验证 |
| **Viper** | v1.17.0 | 配置管理（YAML + 环境变量覆盖） |
| **Logrus** | v1.9.3 | 结构化日志（支持 JSON/Text 格式） |
| **MySQL Driver** | — | GORM MySQL 驱动 |

### 前端

| 技术 | 版本 | 用途 |
|------|------|------|
| **Vue 3** | ^3.3.4 | 渐进式前端框架 (Composition API) |
| **Vite** | ^4.4.9 | 构建工具 |
| **Vue Router** | ^4.2.4 | SPA 路由管理 |
| **Pinia** | ^2.1.6 | 状态管理（替代 Vuex） |
| **Axios** | ^1.5.0 | HTTP 请求库 |
| **Element Plus** | ^2.3.14 | UI 组件库 |
| **Day.js** | ^1.11.9 | 日期处理 |
| **Sass** | ^1.66.1 | CSS 预处理器 |

### 基础设施

| 技术 | 用途 |
|------|------|
| **MySQL 8.0** | 关系型数据库 |
| **Redis 7** | 缓存 / 会话管理 |
| **Docker** | 容器化部署 |
| **Docker Compose** | 多容器编排 |
| **Nginx** | 反向代理 / HTTPS 终端 |

---

## 4. 目录结构

```
flower-shop-backend/                     flower-shop-frontend/
├── cmd/                                 ├── index.html
│   └── main.go          [入口]          ├── package.json
├── configs/                             ├── vite.config.js
│   ├── config.go        [配置结构体]     ├── .env
│   └── config.yaml      [配置文件]      └── src/
├── internal/                                ├── main.js            [入口]
│   ├── handler/         [HTTP处理器]        ├── App.vue            [根组件]
│   │   ├── user_handler.go                  ├── api/              [API封装]
│   │   ├── product_handler.go               │   ├── auth.js
│   │   ├── order_handler.go                 │   ├── product.js
│   │   └── cart_handler.go                  │   ├── cart.js
│   ├── service/         [业务逻辑]           │   ├── order.js
│   │   ├── user_service.go                  │   ├── user.js
│   │   ├── product_service.go               │   └── admin.js
│   │   ├── order_service.go                 ├── router/
│   │   └── cart_service.go                  │   └── index.js       [路由]
│   ├── repository/      [数据访问]           ├── store/
│   │   ├── user_repository.go               │   ├── cart.js        [购物车状态]
│   │   ├── product_repository.go            │   └── user.js        [用户状态]
│   │   ├── order_repository.go              ├── utils/
│   │   └── cart_repository.go               │   └── request.js     [Axios封装]
│   ├── model/           [数据模型]           ├── components/
│   │   ├── user.go                          │   └── ProductCard.vue
│   │   ├── product.go                       └── views/
│   │   ├── order.go                             ├── user/          [C端页面]
│   │   ├── cart.go                              │   ├── Layout.vue
│   │   └── role.go                              │   ├── Home.vue
│   ├── middleware/      [中间件]                │   ├── Products.vue
│   │   └── auth.go                             │   ├── ProductDetail.vue
│   └── router/          [路由配置]              │   ├── Cart.vue
│       └── router.go                           │   ├── Orders.vue
├── pkg/                   [公共包]              │   ├── OrderDetail.vue
│   ├── database/                               │   ├── Login.vue
│   │   └── database.go                         │   ├── Profile.vue
│   ├── redis/                                  │   ├── Addresses.vue
│   │   └── redis.go                            │   └── AddressEdit.vue
│   ├── util/                                   └── admin/         [管理端页面]
│   │   ├── jwt.go                                  ├── Layout.vue
│   │   ├── logger.go                               ├── Dashboard.vue
│   │   └── response.go                             ├── Products.vue
│   └── wechat/                                     ├── ProductEdit.vue
│       └── payment.go                              ├── Orders.vue
├── docker/                                         ├── OrderDetail.vue
│   ├── Dockerfile                                  └── Users.vue
│   ├── docker-compose.yml
│   └── init.sql
├── docs/
│   ├── API.md
│   ├── DEPLOYMENT.md
│   └── QUICKSTART.md
├── Makefile
├── go.mod
└── go.sum
```

---

## 5. 分层架构设计

该项目采用经典的 **三层架构 (Handler → Service → Repository)**，遵循单一职责原则：

```mermaid
graph TB
    subgraph "Router 路由层"
        RT[router.go<br/>路由注册]
    end

    subgraph "Middleware 中间件层"
        MW1[CORS 跨域处理]
        MW2[JWT Auth Token验证]
        MW3[Admin Auth 角色鉴权]
    end

    subgraph "Handler 处理器层"
        H1[UserHandler]
        H2[ProductHandler]
        H3[OrderHandler]
        H4[CartHandler]
    end

    subgraph "Service 业务逻辑层"
        S1[UserService<br/>登录认证/地址管理]
        S2[ProductService<br/>商品管理/分类]
        S3[OrderService<br/>订单流程/支付/事务]
        S4[CartService<br/>购物车操作]
    end

    subgraph "Repository 数据访问层"
        R1[UserRepository<br/>用户CRUD + Redis缓存]
        R2[ProductRepository<br/>商品CRUD + Redis缓存]
        R3[OrderRepository<br/>订单CRUD + 统计]
        R4[CartRepository<br/>购物车CRUD]
    end

    RT --> MW1 --> MW2 --> MW3
    MW3 --> H1 & H2 & H3 & H4
    H1 --> S1 --> R1
    H2 --> S2 --> R2
    H3 --> S3 --> R3 & R1 & R2
    H4 --> S4 --> R4 & R2

    style RT fill:#f9f9f9
    style MW1 fill:#fff3cd
    style MW2 fill:#fff3cd
    style MW3 fill:#fff3cd
    style H1 fill:#d1ecf1
    style S1 fill:#d4edda
    style R1 fill:#f8d7da
```

### 各层职责

| 层级 | 职责 | 约束 |
|------|------|------|
| **Router** | 注册路由、绑定中间件、分组管理 | 不包含业务逻辑 |
| **Middleware** | CORS、JWT验证、角色鉴权 | 无状态、可插拔 |
| **Handler** | 请求参数绑定与校验、调用 Service、构造响应 | 不包含业务逻辑 |
| **Service** | 核心业务逻辑、事务编排、调用外部服务 | 不直接操作 HTTP 请求/响应 |
| **Repository** | 数据库 CRUD、Redis 缓存读写 | 不包含业务逻辑 |
| **Model** | 数据结构定义 (GORM Tag + JSON Tag) | 纯 POJO |
| **pkg/** | 基础设施封装 (DB/Redis/JWT/Log/微信支付) | 可被任意层引用 |

---

## 6. 数据模型与ER图

### 6.1 ER 关系图

```mermaid
erDiagram
    User ||--o{ Address : "拥有"
    User ||--o{ Cart : "拥有"
    User ||--o{ Order : "下单"
    Cart }o--|| Product : "包含"
    Order ||--o{ OrderItem : "包含"
    OrderItem }o--|| Product : "关联"
    Order ||--o{ OrderStatusHistory : "记录"
    Product }o--|| Category : "属于"
    Category ||--o{ Category : "父子分类"
    Role ||--o{ Permission : "拥有"

    User {
        uint ID PK
        string OpenID UK
        string Nickname
        string AvatarURL
        string Phone
        int Gender
        string Role "user/admin"
        int Status "1正常 0禁用"
    }

    Address {
        uint ID PK
        uint UserID FK
        string ContactName
        string Phone
        string Province
        string City
        string District
        string Detail
        int IsDefault
    }

    Product {
        uint ID PK
        string Name
        string Sn UK
        uint CategoryID FK
        float Price
        float MarketPrice
        int Stock
        string Unit
        int Sales
        int Status "1上架 0下架"
    }

    Category {
        uint ID PK
        string Name
        uint ParentID "0=顶级分类"
        int Sort
    }

    Cart {
        uint ID PK
        uint UserID FK
        uint ProductID FK
        int Quantity
    }

    Order {
        uint ID PK
        string OrderNo UK
        uint UserID FK
        float TotalAmount
        float PayAmount
        int PayStatus "0未付 1已付 2失败"
        int Status "0待付 1待发 2已发 3完成 4取消 5退款"
        string ExpressCompany
        string ExpressNo
    }

    OrderItem {
        uint ID PK
        uint OrderID FK
        uint ProductID FK
        string ProductName
        float Price
        int Quantity
        float Total
    }

    OrderStatusHistory {
        uint ID PK
        uint OrderID FK
        int Status
        string Remark
    }
```

### 6.2 核心模型说明

| 模型 | 表名 | 说明 |
|------|------|------|
| **User** | users | 用户表，关联微信 OpenID，支持 user/admin 角色 |
| **Address** | addresses | 收获地址，支持软删除 (status=0) |
| **Category** | categories | 商品分类，支持多级 (parentId 自关联) |
| **Product** | products | 商品表，含价格、库存、销量、状态 |
| **ProductImage** | product_images | 商品图片 (JSON 数组) |
| **Cart** | carts | 购物车，userID+productID 联合唯一索引 |
| **Order** | orders | 订单主表，含物流、支付信息 |
| **OrderItem** | order_items | 订单商品快照 (下单时锁定价格) |
| **OrderStatusHistory** | order_status_histories | 订单状态变更记录 |
| **Role** | roles | 角色定义 |
| **Permission** | permissions | 权限定义 (路径+方法) |

---

## 7. API 接口文档

### 7.1 接口总览

```
Base URL: http://localhost:8080
API Version: v1
Auth: Bearer Token (JWT)
Content-Type: application/json
```

### 7.2 统一响应格式

```json
// 成功
{ "code": 0, "message": "success", "data": {} }

// 分页
{ "code": 0, "message": "success", "data": { "list": [], "total": 100, "page": 1, "pageSize": 10, "totalPage": 10 } }

// 错误
{ "code": 400, "message": "错误信息", "data": null }
```

### 7.3 接口列表

```mermaid
graph LR
    subgraph "公开接口 (无需Token)"
        A1[POST /auth/login]
        A2[POST /auth/register]
    end

    subgraph "用户接口 (需Token)"
        B1[GET/PUT /user/profile]
        B2[CRUD /user/addresses]
        B3[GET /products + 搜索/分类/详情/热销]
        B4[CRUD /cart]
        B5[CRUD /orders + 支付/取消/确认]
    end

    subgraph "管理接口 (需Token + Admin角色)"
        C1[CRUD /admin/products]
        C2[CRUD /admin/categories]
        C3[GET /admin/orders + 发货]
        C4[GET /admin/stats/orders]
    end

    A1 --> B1
    A1 --> B3
    B3 --> B4 --> B5
    C1 --> C3 --> C4
```

### 7.4 完整接口表

#### 认证接口

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/v1/auth/login` | 否 | 微信登录 (code → token) |
| POST | `/api/v1/auth/register` | 否 | 微信注册 |

#### 用户接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/user/profile` | 获取个人信息 |
| PUT | `/api/v1/user/profile` | 更新个人信息 |
| POST | `/api/v1/user/bind-phone` | 绑定手机号 |
| GET | `/api/v1/user/addresses` | 获取地址列表 |
| POST | `/api/v1/user/addresses` | 创建地址 |
| PUT | `/api/v1/user/addresses/:id` | 更新地址 |
| DELETE | `/api/v1/user/addresses/:id` | 删除地址(软删除) |

#### 商品接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/products` | 商品列表 (?categoryId=&keyword=&page=&pageSize=) |
| GET | `/api/v1/products/categories` | 分类列表 (含子分类树) |
| GET | `/api/v1/products/:id` | 商品详情 |
| GET | `/api/v1/products/hot` | 热销商品 (?limit=10) |

#### 购物车接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/cart` | 获取购物车列表 |
| GET | `/api/v1/cart/count` | 获取商品数量 |
| POST | `/api/v1/cart` | 添加到购物车 |
| PUT | `/api/v1/cart/quantity?productId=` | 更新数量 |
| DELETE | `/api/v1/cart/:productId` | 移除商品 |
| POST | `/api/v1/cart/clear` | 清空购物车 |

#### 订单接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/orders` | 创建订单 (含库存扣减事务) |
| GET | `/api/v1/orders` | 订单列表 (?status=&page=&pageSize=) |
| GET | `/api/v1/orders/:id` | 订单详情 |
| POST | `/api/v1/orders/:orderNo/pay` | 发起微信支付 |
| POST | `/api/v1/orders/:orderNo/cancel` | 取消订单 (恢复库存) |
| POST | `/api/v1/orders/:orderNo/confirm` | 确认收货 |
| POST | `/api/v1/payment/wechat/notify` | 微信支付回调 |

#### 管理接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/admin/products` | 商品列表 |
| POST | `/api/v1/admin/products` | 创建商品 |
| PUT | `/api/v1/admin/products/:id` | 更新商品 |
| DELETE | `/api/v1/admin/products/:id` | 删除商品 |
| POST | `/api/v1/admin/products/:id/toggle` | 上下架 |
| GET/POST/PUT/DELETE | `/api/v1/admin/categories` | 分类CRUD |
| GET | `/api/v1/admin/orders` | 所有订单 |
| POST | `/api/v1/admin/orders/:orderNo/ship` | 发货 |
| GET | `/api/v1/admin/stats/orders` | 订单统计 |

### 7.5 错误码

| 错误码 | HTTP状态 | 说明 |
|--------|----------|------|
| 0 | 200 | 成功 |
| 400 | 200 | 请求参数错误 |
| 401 | 200 | 未登录或 Token 无效/过期 |
| 403 | 200 | 权限不足（非管理员） |
| 404 | 200 | 资源不存在 |
| 500 | 200 | 服务器内部错误 |

---

## 8. 认证与权限体系

### 8.1 JWT 认证流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Server as 服务端
    participant WX as 微信开放平台

    Client->>WX: wx.login() 获取 code
    WX-->>Client: 临时 code
    Client->>Server: POST /auth/login {code}
    Server->>WX: code2Session 换取 openid
    WX-->>Server: openid + session_key
    Server->>Server: 查询/创建用户
    Server->>Server: 签发 JWT Token<br/>(userId + openid + role + expire)
    Server-->>Client: {token, user}

    Note over Client,Server: 后续请求
    Client->>Server: Authorization: Bearer <token>
    Server->>Server: JWT 验证 → 解析 userId/openid/role
    Server->>Server: 注入 Gin Context
    Server-->>Client: 响应数据
```

### 8.2 JWT Claims 结构

```go
type Claims struct {
    UserID uint   `json:"userId"`
    OpenID string `json:"openid"`
    Role   string `json:"role"`   // "user" | "admin"
    jwt.RegisteredClaims          // ExpiresAt, IssuedAt, Issuer
}
```

### 8.3 中间件链

| 中间件 | 作用域 | 功能 |
|--------|--------|------|
| **CORS()** | 全局 | 允许跨域、处理 OPTIONS 预检 |
| **gin.Recovery()** | 全局 | Panic 恢复 |
| **JWTAuth()** | 用户路由组 | 验证 Bearer Token，注入 userId/role 到 Context |
| **AdminAuth()** | 管理路由组 | 检查 role == "admin" |

---

## 9. 缓存策略

### 9.1 Redis 缓存设计

```mermaid
graph LR
    subgraph "缓存策略"
        P1["商品详情<br/>Key: product:{id}<br/>TTL: 3600s"]
        P2["分类树<br/>Key: categories<br/>TTL: 3600s"]
        P3["商品列表<br/>Key: products:list<br/>TTL: 1800s"]
        P4["用户信息<br/>Key: user:{id}<br/>TTL: 3600s"]
        P5["OpenID索引<br/>Key: openid:{openid}<br/>TTL: 3600s"]
    end

    style P1 fill:#f8d7da
    style P2 fill:#f8d7da
    style P3 fill:#f8d7da
    style P4 fill:#f8d7da
    style P5 fill:#f8d7da
```

### 9.2 缓存失效策略

| 操作 | 失效的缓存 |
|------|-----------|
| 更新商品 | `product:{id}` |
| 更新库存 | `product:{id}` |
| 删除商品 | `product:{id}` |
| 更新/删除分类 | `categories` |
| 更新用户 | `user:{id}`, `openid:{openid}` |
| 批量更新商品列表 | `products:list` |

### 9.3 Cache-Aside 模式

```
读取流程: 查缓存 → 命中返回 / 未命中查DB → 写缓存 → 返回
写入流程: 更新DB → 删除/更新缓存
```

---

## 10. 订单状态机

```mermaid
stateDiagram-v2
    [*] --> 待支付: 创建订单<br/>(扣减库存)
    待支付 --> 待发货: 支付成功<br/>(微信回调/主动支付)
    待支付 --> 已取消: 用户取消<br/>(恢复库存)
    待支付 --> 已取消: 超时未支付
    待发货 --> 已发货: 管理员发货<br/>(录入物流单号)
    已发货 --> 已完成: 用户确认收货
    已完成 --> [*]
    已取消 --> [*]

    note right of 待支付: status=0, payStatus=0
    note right of 待发货: status=1, payStatus=1
    note right of 已发货: status=2
    note right of 已完成: status=3
    note right of 已取消: status=4
```

| 状态码 | 状态名 | 说明 | 可执行操作 |
|--------|--------|------|-----------|
| 0 | 待支付 | 订单创建，等待付款 | 支付、取消 |
| 1 | 待发货 | 已付款，等待发货 | 管理员发货 |
| 2 | 已发货 | 已发货，运输中 | 确认收货 |
| 3 | 已完成 | 用户确认收货 | — |
| 4 | 已取消 | 订单取消 | — |
| 5 | 已退款 | 已退款 | — |

### 创建订单事务

```
BEGIN TX
  → 创建 Order 记录
  → 批量创建 OrderItem 记录
  → 扣减商品库存 (stock -= quantity)
  → 增加商品销量 (sales += quantity)
COMMIT TX
  → 记录订单状态变更历史
```

---

## 11. Docker 部署流程

### 11.1 架构图

```mermaid
graph TB
    subgraph "Docker Compose 编排"
        subgraph "flower-network (bridge)"
            A[flower-shop-app<br/>Go 应用 :8080]
            B[flower-shop-mysql<br/>MySQL 8.0 :3306]
            C[flower-shop-redis<br/>Redis 7 :6379]
        end
    end

    subgraph "持久化卷"
        V1[mysql_data<br/>MySQL 数据持久化]
        V2[redis_data<br/>Redis 数据持久化]
    end

    B --- V1
    C --- V2
    A -->|depends_on| B
    A -->|depends_on| C

    style A fill:#d1ecf1
    style B fill:#f8d7da
    style C fill:#f8d7da
```

### 11.2 前置条件

- **Docker** ≥ 20.10
- **Docker Compose** ≥ 1.29 (或 `docker compose` 插件)
- 确保端口 `8080`、`3306`、`6379` 未被占用

### 11.3 快速部署 (3 步)

#### Step 1: 进入 docker 目录

```bash
cd flower-shop-backend/docker
```

#### Step 2: 一键启动所有服务

```bash
docker-compose up -d
```

此命令将自动：
1. 拉取 `mysql:8.0` 和 `redis:7-alpine` 镜像
2. 基于 `Dockerfile` 构建 Go 应用镜像（多阶段构建）
3. 启动 MySQL 容器，执行 `init.sql` 初始化数据库和示例数据
4. 启动 Redis 容器
5. 启动 Go 应用容器

#### Step 3: 验证部署

```bash
# 查看容器状态
docker-compose ps

# 查看应用日志
docker-compose logs -f app

# 健康检查
curl http://localhost:8080/health
# → {"code":0,"message":"success","data":{"status":"ok"}}

# 测试分类接口
curl http://localhost:8080/api/v1/products/categories
```

### 11.4 使用 Makefile

```bash
# 构建镜像
make docker-build

# 启动所有服务
make docker-up

# 查看日志
make docker-logs

# 停止所有服务
make docker-down
```

### 11.5 Docker Compose 配置详解

```yaml
# docker/docker-compose.yml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: flower-shop-mysql
    restart: always                              # 自动重启
    environment:
      MYSQL_ROOT_PASSWORD: root                  # ⚠️ 生产环境请修改
      MYSQL_DATABASE: flower_shop
      MYSQL_USER: flower
      MYSQL_PASSWORD: flower123                  # ⚠️ 生产环境请修改
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql                # 数据持久化
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql  # 初始化脚本
    networks:
      - flower-network

  redis:
    image: redis:7-alpine
    container_name: flower-shop-redis
    restart: always
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - flower-network

  app:
    build:
      context: ..                                # 构建上下文 = 项目根目录
      dockerfile: docker/Dockerfile
    container_name: flower-shop-app
    restart: always
    ports:
      - "8080:8080"
    environment:                                 # 环境变量覆盖 config.yaml
      - SERVER_PORT=8080
      - DATABASE_HOST=mysql                      # 容器间通过服务名通信
      - DATABASE_PORT=3306
      - DATABASE_USER=root
      - DATABASE_PASSWORD=root
      - DATABASE_DBNAME=flower_shop
      - REDIS_HOST=redis
      - REDIS_PORT=6379
    depends_on:                                  # 启动顺序
      - mysql
      - redis
    networks:
      - flower-network

volumes:
  mysql_data:                                    # 命名卷
  redis_data:

networks:
  flower-network:
    driver: bridge
```

### 11.6 Dockerfile 详解 (多阶段构建)

```dockerfile
# ====== 阶段1: 构建 ======
FROM golang:1.21-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct    # 国内代理加速
ENV CGO_ENABLED=0                        # 静态编译
ENV GOOS=linux
ENV GOARCH=amd64
COPY go.mod go.sum ./
RUN go mod download                      # 缓存依赖层
COPY . .
RUN go build -o main ./cmd/main.go       # 编译二进制

# ====== 阶段2: 运行 ======
FROM alpine:latest                       # 极小镜像 (~5MB)
WORKDIR /app
RUN apk --no-cache add ca-certificates   # HTTPS 证书
COPY --from=builder /app/main .
COPY --from=builder /app/configs/config.yaml ./configs/
EXPOSE 8080
CMD ["./main"]
```

**镜像大小**: 最终镜像约 15-20MB（Alpine + 静态编译的 Go 二进制）

### 11.7 数据库初始化 (init.sql)

```sql
-- 创建 flower_shop 数据库
CREATE DATABASE IF NOT EXISTS flower_shop
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE flower_shop;

-- 初始化4个商品分类
INSERT INTO categories (name, icon, desc, sort, status) VALUES
('鲜花', 'flower-icon.png', '各类鲜花', 1, 1),
('盆栽', 'plant-icon.png', '绿植盆栽', 2, 1),
('干花', 'dried-flower-icon.png', '干花制品', 3, 1),
('花束', 'bouquet-icon.png', '精美花束', 4, 1);

-- 初始化3个示例商品
INSERT INTO products (name, sn, category_id, price, market_price, stock, unit, image, description, status, sort) VALUES
('红玫瑰', 'ROSE-001', 1, 99.00, 129.00, 100, '束', 'rose.jpg', '经典红玫瑰，表达爱意', 1, 1),
('百合花', 'LILY-001', 1, 88.00, 108.00, 80, '束', 'lily.jpg', '纯洁的百合花', 1, 2),
('郁金香', 'TULIP-001', 1, 78.00, 98.00, 60, '束', 'tulip.jpg', '美丽的郁金香', 1, 3);
```

> **注意**: GORM AutoMigrate 会在应用启动时自动创建其余表结构。

### 11.8 常用运维命令

```bash
# ====== 容器管理 ======
docker-compose ps                     # 查看所有容器状态
docker-compose up -d                  # 后台启动
docker-compose down                   # 停止并删除容器
docker-compose down -v                # 停止并删除容器+数据卷 ⚠️
docker-compose restart app            # 重启应用

# ====== 日志查看 ======
docker-compose logs -f app            # 实时查看应用日志
docker-compose logs --tail=100 app    # 查看最近100行
docker-compose logs mysql             # 查看 MySQL 日志

# ====== 进入容器 ======
docker exec -it flower-shop-app sh          # 进入应用容器
docker exec -it flower-shop-mysql bash      # 进入 MySQL 容器
docker exec -it flower-shop-mysql mysql -uroot -proot flower_shop  # 直接连接数据库

# ====== 数据库操作 ======
# 备份
docker exec flower-shop-mysql mysqldump -uroot -proot flower_shop > backup.sql
# 恢复
docker exec -i flower-shop-mysql mysql -uroot -proot flower_shop < backup.sql

# ====== 重新构建 ======
docker-compose build --no-cache app  # 无缓存重新构建
docker-compose up -d --build         # 构建并启动
```

### 11.9 完整部署检查清单

| 步骤 | 命令 | 预期结果 |
|------|------|----------|
| 1. 启动服务 | `docker-compose up -d` | 3个容器 Running |
| 2. 检查状态 | `docker-compose ps` | 全部 Up |
| 3. 健康检查 | `curl localhost:8080/health` | `{"status":"ok"}` |
| 4. 分类接口 | `curl localhost:8080/api/v1/products/categories` | 返回4个分类 |
| 5. 商品接口 | `curl localhost:8080/api/v1/products` | 返回3个商品 |
| 6. 查看日志 | `docker-compose logs app` | 无 ERROR |

---

## 12. 生产环境部署

### 12.1 推荐架构

```mermaid
graph TB
    subgraph "生产环境"
        N[Nginx :80/:443<br/>反向代理 + HTTPS]
        A[Go App :8080<br/>Systemd 管理]
        M[(MySQL :3306)]
        R[(Redis :6379)]
    end

    Internet --> N
    N --> A
    A --> M
    A --> R

    style N fill:#fff3cd
    style A fill:#d1ecf1
    style M fill:#f8d7da
    style R fill:#f8d7da
```

### 12.2 环境变量覆盖

```bash
# 生产环境使用环境变量覆盖敏感配置
export SERVER_PORT=8080
export SERVER_MODE=release            # Gin release 模式
export DATABASE_HOST=localhost
export DATABASE_PORT=3306
export DATABASE_USER=flower_app
export DATABASE_PASSWORD=<强密码>
export DATABASE_DBNAME=flower_shop
export REDIS_HOST=localhost
export REDIS_PORT=6379
export REDIS_PASSWORD=<强密码>
export JWT_SECRET=<随机64位密钥>
export LOG_LEVEL=info
export LOG_FORMAT=json
export LOG_OUTPUT=file               # 输出到文件
```

### 12.3 Systemd 服务配置

```ini
# /etc/systemd/system/flower-shop.service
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
```

### 12.4 Nginx 反向代理

```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    # 客户端上传大小限制
    client_max_body_size 10m;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # 超时设置
        proxy_connect_timeout 30s;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
    }
}
```

### 12.5 安全建议

| 类别 | 措施 |
|------|------|
| **数据库** | 使用独立用户、限制访问IP、定期备份 |
| **Redis** | 设置密码 `requirepass`、绑定内网IP、禁用 `FLUSHDB`/`CONFIG` |
| **JWT** | 使用强随机密钥、合理设置过期时间（24h） |
| **防火墙** | 仅开放 80/443 端口，3306/6379 仅内网访问 |
| **HTTPS** | 使用 Let's Encrypt 免费证书 (`certbot`) |
| **日志** | 配置 logrotate 日志轮转（保留7天） |

---

## 附录

### A. 项目启动命令速查

```bash
# ====== 后端 ======
cd flower-shop-backend
make run          # 直接运行
make build        # 编译
make test         # 测试
make docker-up    # Docker Compose 启动
make docker-down  # Docker Compose 停止

# ====== 前端 ======
cd flower-shop-frontend
npm install       # 安装依赖
npm run dev       # 开发模式 (localhost:3000)
npm run build     # 生产构建
npm run preview   # 预览构建结果
```

### B. 端口规划

| 服务 | 开发环境 | 容器环境 |
|------|----------|----------|
| 前端 Vite | 3000 | — |
| 后端 API | 8080 | 8080 |
| MySQL | 3306 | 3306 |
| Redis | 6379 | 6379 |

### C. 待完善功能

- [ ] 微信支付 XML 响应解析（当前简化处理）
- [ ] 短信验证码真实对接
- [ ] 微信 code2Session 真实对接
- [ ] 订单超时自动取消（延迟队列）
- [ ] 商品图片上传（OSS/CDN）
- [ ] 优惠券/满减活动
- [ ] 数据统计完善（Dashboard 图表）
- [ ] 接口限流（令牌桶/漏桶）
- [ ] APM 监控（Prometheus + Grafana）

---

> 📚 **相关文档**: [API接口文档](API.md) | [快速开始](QUICKSTART.md) | [部署指南](DEPLOYMENT.md)  
> 🏗️ **技术架构**: Go 1.21 + Gin + GORM + MySQL 8.0 + Redis 7 + Vue 3 + Element Plus + Docker
