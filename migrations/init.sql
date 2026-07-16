-- 小石面包店管理系统 - SQLite 数据库初始化脚本
-- 说明：开发期由 Go 代码 AutoMigrate 自动建表；生产环境可用此脚本做受控建库。
-- 用法：sqlite3 bakery.db < migrations/init.sql
-- 注意：SQLite 使用单文件数据库，无需建库语句；直接指向 .db 文件即可。

-- 用户
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(64) NOT NULL,
    password VARCHAR(128) NOT NULL,
    name VARCHAR(64),
    role VARCHAR(32) DEFAULT 'staff',
    status INTEGER DEFAULT 1,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    UNIQUE(username)
);
CREATE INDEX IF NOT EXISTS idx_users_deleted ON users(deleted_at);

-- 原料
CREATE TABLE IF NOT EXISTS materials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128),
    category VARCHAR(64),
    unit VARCHAR(16),
    spec VARCHAR(128),
    cost_price REAL DEFAULT 0,
    safety_stock REAL DEFAULT 0,
    shelf_life_days INTEGER DEFAULT 0,
    supplier VARCHAR(128),
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    UNIQUE(code)
);
CREATE INDEX IF NOT EXISTS idx_materials_name ON materials(name);
CREATE INDEX IF NOT EXISTS idx_materials_deleted ON materials(deleted_at);

-- 成品
CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128),
    category VARCHAR(64),
    price REAL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    UNIQUE(code)
);
CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);
CREATE INDEX IF NOT EXISTS idx_products_deleted ON products(deleted_at);

-- 库存余额（按原料汇总）
CREATE TABLE IF NOT EXISTS inventories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    material_id INTEGER NOT NULL,
    quantity REAL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    UNIQUE(material_id)
);
CREATE INDEX IF NOT EXISTS idx_inventories_deleted ON inventories(deleted_at);

-- 入库批次（FIFO 用）
CREATE TABLE IF NOT EXISTS stock_ins (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    material_id INTEGER NOT NULL,
    batch_no VARCHAR(64),
    quantity REAL,
    remaining REAL,
    unit_cost REAL,
    production_date DATETIME,
    expiry_date DATETIME,
    operator VARCHAR(64),
    note VARCHAR(255),
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_stock_ins_material ON stock_ins(material_id);
CREATE INDEX IF NOT EXISTS idx_stock_ins_expiry ON stock_ins(expiry_date);
CREATE INDEX IF NOT EXISTS idx_stock_ins_batch ON stock_ins(batch_no);
CREATE INDEX IF NOT EXISTS idx_stock_ins_deleted ON stock_ins(deleted_at);

-- 出库记录
CREATE TABLE IF NOT EXISTS stock_outs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    material_id INTEGER NOT NULL,
    quantity REAL,
    purpose VARCHAR(32),
    production_id INTEGER,
    operator VARCHAR(64),
    note VARCHAR(255),
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_stock_outs_material ON stock_outs(material_id);
CREATE INDEX IF NOT EXISTS idx_stock_outs_deleted ON stock_outs(deleted_at);

-- 盘点记录
CREATE TABLE IF NOT EXISTS stock_checks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    material_id INTEGER NOT NULL,
    system_qty REAL,
    actual_qty REAL,
    diff REAL,
    operator VARCHAR(64),
    note VARCHAR(255),
    checked_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_stock_checks_material ON stock_checks(material_id);
CREATE INDEX IF NOT EXISTS idx_stock_checks_deleted ON stock_checks(deleted_at);

-- 配方
CREATE TABLE IF NOT EXISTS recipes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL,
    name VARCHAR(128),
    yield REAL,
    unit VARCHAR(16),
    note VARCHAR(255),
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_recipes_product ON recipes(product_id);
CREATE INDEX IF NOT EXISTS idx_recipes_deleted ON recipes(deleted_at);

-- 配方原料明细
CREATE TABLE IF NOT EXISTS recipe_materials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    recipe_id INTEGER NOT NULL,
    material_id INTEGER NOT NULL,
    quantity REAL,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_recipe_materials_recipe ON recipe_materials(recipe_id);
CREATE INDEX IF NOT EXISTS idx_recipe_materials_material ON recipe_materials(material_id);
CREATE INDEX IF NOT EXISTS idx_recipe_materials_deleted ON recipe_materials(deleted_at);

-- 生产计划
CREATE TABLE IF NOT EXISTS production_plans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL,
    recipe_id INTEGER NOT NULL,
    plan_qty REAL,
    plan_date DATETIME,
    status VARCHAR(16) DEFAULT 'planned',
    operator VARCHAR(64),
    note VARCHAR(255),
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_production_product ON production_plans(product_id);
CREATE INDEX IF NOT EXISTS idx_production_recipe ON production_plans(recipe_id);
CREATE INDEX IF NOT EXISTS idx_production_status ON production_plans(status);
CREATE INDEX IF NOT EXISTS idx_production_deleted ON production_plans(deleted_at);

-- POS 导入数据
CREATE TABLE IF NOT EXISTS pos_data (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_file VARCHAR(128),
    order_no VARCHAR(64),
    product_name VARCHAR(128),
    qty REAL,
    amount REAL,
    sale_date DATETIME,
    imported_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_pos_order ON pos_data(order_no);
CREATE INDEX IF NOT EXISTS idx_pos_product ON pos_data(product_name);
CREATE INDEX IF NOT EXISTS idx_pos_sale_date ON pos_data(sale_date);
CREATE INDEX IF NOT EXISTS idx_pos_deleted ON pos_data(deleted_at);

-- 预警通知配置（系统配置：钉钉机器人 / 微信方糖）
CREATE TABLE IF NOT EXISTS notification_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    channel VARCHAR(16) NOT NULL,
    name VARCHAR(128),
    webhook VARCHAR(512),
    secret VARCHAR(256),
    enabled INTEGER DEFAULT 1,
    notify_safety_stock INTEGER DEFAULT 1,
    notify_expiry INTEGER DEFAULT 1,
    at_mobiles TEXT,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_noti_channel ON notification_configs(channel);
CREATE INDEX IF NOT EXISTS idx_noti_deleted ON notification_configs(deleted_at);

-- 系统设置（K/V 存储）
CREATE TABLE IF NOT EXISTS system_settings (
    key VARCHAR(128) PRIMARY KEY,
    value TEXT
);
