# 花卉销售系统 API 文档

## 基础信息

- **Base URL**: `http://localhost:8080`
- **API 版本**: v1
- **Content-Type**: `application/json`
- **认证方式**: Bearer Token (JWT)

## 统一响应格式

### 成功响应
```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "错误信息",
  "data": null
}
```

### 分页响应
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [],
    "total": 100,
    "page": 1,
    "pageSize": 10,
    "totalPage": 10
  }
}
```

---

## 认证接口

### 1. 微信登录

**请求**
```
POST /api/v1/auth/login
Content-Type: application/json
```

**请求体**
```json
{
  "code": "0a1G0Vyy0BwH0e1Vyy0BwH0e1G0Vyy0a"
}
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "openid": "openid_xxx",
      "nickname": "用户昵称",
      "avatarUrl": "https://xxx/avatar.jpg",
      "phone": "13800138000",
      "gender": 1,
      "role": "user",
      "status": 1
    }
  }
}
```

### 2. 微信注册

**请求**
```
POST /api/v1/auth/register
Content-Type: application/json
```

**请求体**
```json
{
  "code": "0a1G0Vyy0BwH0e1Vyy0BwH0e1G0Vyy0a",
  "nickname": "新用户",
  "avatar": "https://xxx/avatar.jpg",
  "phone": "13800138000",
  "verifyCode": "123456"
}
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 2,
      "nickname": "新用户",
      "avatarUrl": "https://xxx/avatar.jpg",
      "phone": "13800138000",
      "role": "user"
    }
  }
}
```

---

## 用户接口

> 所有用户接口需要在 Header 中携带 `Authorization: Bearer <token>`

### 1. 获取用户信息

**请求**
```
GET /api/v1/user/profile
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "openid": "openid_xxx",
    "nickname": "用户昵称",
    "avatarUrl": "https://xxx/avatar.jpg",
    "phone": "13800138000",
    "gender": 1,
    "birthday": "1990-01-01",
    "role": "user",
    "status": 1,
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

### 2. 更新用户信息

**请求**
```
PUT /api/v1/user/profile
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "nickname": "新昵称",
  "avatar": "https://xxx/new-avatar.jpg",
  "gender": 2,
  "birthday": "1995-05-20"
}
```

### 3. 绑定手机号

**请求**
```
POST /api/v1/user/bind-phone
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "phone": "13800138000",
  "code": "123456"
}
```

---

## 收货地址

### 1. 获取地址列表

**请求**
```
GET /api/v1/user/addresses
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "userId": 1,
      "contactName": "张三",
      "phone": "13800138000",
      "province": "广东省",
      "city": "深圳市",
      "district": "南山区",
      "detail": "科技园 XXX 栋 XXX 室",
      "isDefault": 1,
      "status": 1
    }
  ]
}
```

### 2. 创建地址

**请求**
```
POST /api/v1/user/addresses
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "contactName": "张三",
  "phone": "13800138000",
  "province": "广东省",
  "city": "深圳市",
  "district": "南山区",
  "detail": "科技园 XXX 栋 XXX 室",
  "isDefault": 1
}
```

### 3. 更新地址

**请求**
```
PUT /api/v1/user/addresses/:id
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "contactName": "李四",
  "phone": "13900139000",
  "province": "广东省",
  "city": "深圳市",
  "district": "福田区",
  "detail": "中心区 XXX 号",
  "isDefault": 0
}
```

### 4. 删除地址

**请求**
```
DELETE /api/v1/user/addresses/:id
Authorization: Bearer <token>
```

---

## 商品接口

### 1. 获取分类列表

**请求**
```
GET /api/v1/products/categories
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "鲜花",
      "icon": "flower-icon.png",
      "desc": "各类鲜花",
      "sort": 1,
      "status": 1,
      "parentId": 0,
      "children": [
        {
          "id": 5,
          "name": "玫瑰",
          "icon": "rose-icon.png",
          "desc": "各类玫瑰",
          "sort": 1,
          "status": 1,
          "parentId": 1
        }
      ]
    }
  ]
}
```

### 2. 获取商品列表

**请求**
```
GET /api/v1/products?categoryId=1&keyword=玫瑰&page=1&pageSize=10
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| categoryId | int | 否 | 分类 ID |
| keyword | string | 否 | 搜索关键词 |
| page | int | 否 | 页码，默认 1 |
| pageSize | int | 否 | 每页数量，默认 10 |

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "红玫瑰",
        "sn": "ROSE-001",
        "categoryId": 1,
        "category": {
          "id": 1,
          "name": "鲜花"
        },
        "price": 99.00,
        "marketPrice": 129.00,
        "stock": 100,
        "unit": "束",
        "image": "rose.jpg",
        "images": "[\"rose1.jpg\",\"rose2.jpg\"]",
        "description": "经典红玫瑰，表达爱意",
        "sales": 520,
        "sort": 1,
        "status": 1
      }
    ],
    "total": 20,
    "page": 1,
    "pageSize": 10,
    "totalPage": 2
  }
}
```

### 3. 获取商品详情

**请求**
```
GET /api/v1/products/:id
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "红玫瑰",
    "sn": "ROSE-001",
    "categoryId": 1,
    "category": {
      "id": 1,
      "name": "鲜花"
    },
    "price": 99.00,
    "marketPrice": 129.00,
    "stock": 100,
    "unit": "束",
    "image": "rose.jpg",
    "images": "[\"rose1.jpg\",\"rose2.jpg\"]",
    "description": "经典红玫瑰，表达爱意",
    "detail": "<p>详细描述...</p>",
    "sales": 520,
    "sort": 1,
    "status": 1
  }
}
```

### 4. 获取热销商品

**请求**
```
GET /api/v1/products/hot?limit=10
```

---

## 购物车

### 1. 获取购物车

**请求**
```
GET /api/v1/cart
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "productId": 1,
      "productName": "红玫瑰",
      "image": "rose.jpg",
      "price": 99.00,
      "quantity": 2,
      "stock": 100,
      "sales": 520
    }
  ]
}
```

### 2. 获取购物车数量

**请求**
```
GET /api/v1/cart/count
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "count": 5
  }
}
```

### 3. 添加到购物车

**请求**
```
POST /api/v1/cart
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "productId": 1,
  "quantity": 2
}
```

### 4. 更新数量

**请求**
```
PUT /api/v1/cart/quantity?productId=1
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "quantity": 5
}
```

### 5. 移除商品

**请求**
```
DELETE /api/v1/cart/:productId
Authorization: Bearer <token>
```

### 6. 清空购物车

**请求**
```
POST /api/v1/cart/clear
Authorization: Bearer <token>
```

---

## 订单接口

### 1. 创建订单

**请求**
```
POST /api/v1/orders
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "addressId": 1,
  "productItems": [
    {
      "productId": 1,
      "quantity": 2
    },
    {
      "productId": 2,
      "quantity": 1
    }
  ],
  "postscript": "请小心包装，尽快发货"
}
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "orderNo": "1704067200000001",
    "userId": 1,
    "totalAmount": 287.00,
    "discountAmount": 0,
    "payAmount": 287.00,
    "payType": 1,
    "payStatus": 0,
    "status": 0,
    "receiverName": "张三",
    "receiverPhone": "13800138000",
    "receiverAddress": "广东省深圳市南山区科技园 XXX 栋",
    "postscript": "请小心包装，尽快发货",
    "orderItems": [
      {
        "id": 1,
        "productId": 1,
        "productName": "红玫瑰",
        "image": "rose.jpg",
        "price": 99.00,
        "quantity": 2,
        "total": 198.00
      }
    ]
  }
}
```

### 2. 获取订单列表

**请求**
```
GET /api/v1/orders?status=0&page=1&pageSize=10
Authorization: Bearer <token>
```

**参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| status | int | 否 | 订单状态：0-待支付 1-待发货 2-已发货 3-已完成 4-已取消 |
| page | int | 否 | 页码 |
| pageSize | int | 否 | 每页数量 |

### 3. 获取订单详情

**请求**
```
GET /api/v1/orders/:id
Authorization: Bearer <token>
```

### 4. 支付订单

**请求**
```
POST /api/v1/orders/:orderNo/pay
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "appId": "wx1234567890abcdef",
    "timeStamp": "1704067200",
    "nonceStr": "5K8264ILTKCH16CQ2502SI8ZNMTM67VS",
    "package": "prepay_id=wx202401011200001234567890abcdef",
    "signType": "MD5",
    "paySign": "c9d8b0a1e2f3g4h5i6j7k8l9m0n1o2p3"
  }
}
```

### 5. 取消订单

**请求**
```
POST /api/v1/orders/:orderNo/cancel
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "reason": "不想要了"
}
```

### 6. 确认收货

**请求**
```
POST /api/v1/orders/:orderNo/confirm
Authorization: Bearer <token>
```

---

## 管理员接口

> 所有管理员接口需要 JWT 认证且用户角色为 admin

### 1. 创建商品

**请求**
```
POST /api/v1/admin/products
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "name": "新品玫瑰",
  "sn": "ROSE-002",
  "categoryId": 1,
  "price": 128.00,
  "marketPrice": 158.00,
  "stock": 200,
  "unit": "束",
  "image": "rose2.jpg",
  "images": "[\"rose2-1.jpg\",\"rose2-2.jpg\"]",
  "description": "新品上市",
  "detail": "<p>详细描述...</p>",
  "sort": 1
}
```

### 2. 更新商品

**请求**
```
PUT /api/v1/admin/products/:id
Authorization: Bearer <token>
Content-Type: application/json
```

### 3. 删除商品

**请求**
```
DELETE /api/v1/admin/products/:id
Authorization: Bearer <token>
```

### 4. 上下架商品

**请求**
```
POST /api/v1/admin/products/:id/toggle
Authorization: Bearer <token>
```

### 5. 获取所有订单

**请求**
```
GET /api/v1/admin/orders?status=1&page=1&pageSize=10
Authorization: Bearer <token>
```

### 6. 发货

**请求**
```
POST /api/v1/admin/orders/:orderNo/ship
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**
```json
{
  "expressCompany": "顺丰速运",
  "expressNo": "SF1234567890"
}
```

### 7. 订单统计

**请求**
```
GET /api/v1/admin/stats/orders?startTime=2024-01-01&endTime=2024-12-31
Authorization: Bearer <token>
```

**响应**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "totalOrders": 100,
    "totalAmount": 12345.67
  }
}
```

---

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未登录或 Token 无效 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 订单状态说明

| 状态码 | 说明 |
|--------|------|
| 0 | 待支付 |
| 1 | 待发货 |
| 2 | 已发货 |
| 3 | 已完成 |
| 4 | 已取消 |
| 5 | 已退款 |

## 支付状态说明

| 状态码 | 说明 |
|--------|------|
| 0 | 未支付 |
| 1 | 已支付 |
| 2 | 支付失败 |
