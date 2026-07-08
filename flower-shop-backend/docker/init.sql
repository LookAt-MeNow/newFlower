-- 创建数据库
CREATE DATABASE IF NOT EXISTS flower_shop DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE flower_shop;

-- 初始化管理员账户 (需要后续实现密码加密)
-- INSERT INTO users (openid, nickname, role, status) VALUES ('admin_openid', '管理员', 'admin', 1);

-- 初始化商品分类
INSERT INTO categories (name, icon, desc, sort, status) VALUES
('鲜花', 'flower-icon.png', '各类鲜花', 1, 1),
('盆栽', 'plant-icon.png', '绿植盆栽', 2, 1),
('干花', 'dried-flower-icon.png', '干花制品', 3, 1),
('花束', 'bouquet-icon.png', '精美花束', 4, 1);

-- 初始化示例商品
INSERT INTO products (name, sn, category_id, price, market_price, stock, unit, image, description, status, sort) VALUES
('红玫瑰', 'ROSE-001', 1, 99.00, 129.00, 100, '束', 'rose.jpg', '经典红玫瑰，表达爱意', 1, 1),
('百合花', 'LILY-001', 1, 88.00, 108.00, 80, '束', 'lily.jpg', '纯洁的百合花', 1, 2),
('郁金香', 'TULIP-001', 1, 78.00, 98.00, 60, '束', 'tulip.jpg', '美丽的郁金香', 1, 3);
