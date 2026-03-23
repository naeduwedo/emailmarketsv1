-- AideCMS 数据库初始化脚本
-- 支持 SQLite (默认)
-- 如需 MySQL/PostgreSQL，请根据注释调整数据类型

-- =====================================================
-- 1. 用户和权限相关表
-- =====================================================

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(100) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    avatar TEXT,
    last_login DATETIME,
    status VARCHAR(20) DEFAULT 'active'
);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- 角色表
CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    name VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100),
    description TEXT,
    is_system BOOLEAN DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_roles_deleted_at ON roles(deleted_at);

-- 权限表
CREATE TABLE IF NOT EXISTS permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    name VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(100),
    description TEXT,
    resource VARCHAR(50),
    action VARCHAR(20),
    is_system BOOLEAN DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_permissions_deleted_at ON permissions(deleted_at);

-- 角色权限关联表
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- 用户角色关联表
CREATE TABLE IF NOT EXISTS user_roles (
    user_id INTEGER NOT NULL,
    role_id INTEGER NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

-- =====================================================
-- 2. CMS内容管理表
-- =====================================================

-- 文章表
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    title VARCHAR(200) NOT NULL,
    slug VARCHAR(200) NOT NULL UNIQUE,
    content LONGTEXT,
    excerpt TEXT,
    featured_image VARCHAR(500),
    status VARCHAR(20) DEFAULT 'draft',
    author_id INTEGER NOT NULL,
    category_id INTEGER,
    view_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0,
    published_at DATETIME,
    meta_title VARCHAR(200),
    meta_description TEXT,
    meta_keywords VARCHAR(500),
    FOREIGN KEY (author_id) REFERENCES users(id),
    FOREIGN KEY (category_id) REFERENCES categories(id)
);
CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON posts(deleted_at);
CREATE INDEX IF NOT EXISTS idx_posts_status ON posts(status);
CREATE INDEX IF NOT EXISTS idx_posts_author_id ON posts(author_id);
CREATE INDEX IF NOT EXISTS idx_posts_category_id ON posts(category_id);

-- 分类表
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    parent_id INTEGER,
    sort INTEGER DEFAULT 0,
    image VARCHAR(500),
    meta_title VARCHAR(200),
    meta_description TEXT,
    FOREIGN KEY (parent_id) REFERENCES categories(id)
);
CREATE INDEX IF NOT EXISTS idx_categories_deleted_at ON categories(deleted_at);
CREATE INDEX IF NOT EXISTS idx_categories_parent_id ON categories(parent_id);

-- 标签表
CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    name VARCHAR(50) NOT NULL UNIQUE,
    slug VARCHAR(50) NOT NULL UNIQUE,
    count INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_tags_deleted_at ON tags(deleted_at);

-- 文章标签关联表
CREATE TABLE IF NOT EXISTS post_tags (
    post_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, tag_id)
);

-- 媒体文件表
CREATE TABLE IF NOT EXISTS media (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    user_id INTEGER,
    file_name VARCHAR(255) NOT NULL,
    original_name VARCHAR(255),
    file_path VARCHAR(500) NOT NULL,
    file_url VARCHAR(500),
    file_size INTEGER,
    file_type VARCHAR(50),
    mime_type VARCHAR(100),
    extension VARCHAR(20),
    hash VARCHAR(64),
    width INTEGER,
    height INTEGER,
    thumbnails TEXT,
    description TEXT,
    alt VARCHAR(255),
    title VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    uploaded_at DATETIME,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_media_deleted_at ON media(deleted_at);
CREATE INDEX IF NOT EXISTS idx_media_user_id ON media(user_id);
CREATE INDEX IF NOT EXISTS idx_media_hash ON media(hash);

-- 评论表
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    post_id INTEGER NOT NULL,
    user_id INTEGER,
    parent_id INTEGER DEFAULT 0,
    content TEXT NOT NULL,
    author_name VARCHAR(100),
    author_email VARCHAR(100),
    author_url VARCHAR(200),
    author_ip VARCHAR(45),
    user_agent VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending',
    rating INTEGER DEFAULT 0,
    is_anonymous BOOLEAN DEFAULT 0,
    FOREIGN KEY (post_id) REFERENCES posts(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_comments_deleted_at ON comments(deleted_at);
CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_user_id ON comments(user_id);
CREATE INDEX IF NOT EXISTS idx_comments_parent_id ON comments(parent_id);
CREATE INDEX IF NOT EXISTS idx_comments_status ON comments(status);

-- 菜单表
CREATE TABLE IF NOT EXISTS menus (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    name VARCHAR(100) NOT NULL,
    title VARCHAR(200),
    url VARCHAR(500),
    icon VARCHAR(100),
    target VARCHAR(20) DEFAULT '_self',
    position VARCHAR(50) NOT NULL,
    parent_id INTEGER DEFAULT 0,
    sort INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT 1,
    css_class VARCHAR(100),
    description VARCHAR(500)
);
CREATE INDEX IF NOT EXISTS idx_menus_deleted_at ON menus(deleted_at);

-- =====================================================
-- 3. 支付相关表
-- =====================================================

-- 通用支付表 (PayPal)
CREATE TABLE IF NOT EXISTS payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    paypal_order_id VARCHAR(100),
    amount REAL NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(20),
    payment_status VARCHAR(50) DEFAULT 'CREATED',
    payer_id VARCHAR(100),
    payer_email VARCHAR(255),
    capture_id VARCHAR(100),
    description TEXT,
    reference_id VARCHAR(100),
    approval_url VARCHAR(500),
    return_url VARCHAR(500),
    cancel_url VARCHAR(500),
    metadata TEXT,
    user_id INTEGER,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_payments_deleted_at ON payments(deleted_at);
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_paypal_order_id ON payments(paypal_order_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);

-- 退款记录表
CREATE TABLE IF NOT EXISTS payment_refunds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    payment_id INTEGER NOT NULL,
    refund_id VARCHAR(100) UNIQUE,
    amount REAL NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(20) DEFAULT 'pending',
    reason TEXT,
    note TEXT,
    FOREIGN KEY (payment_id) REFERENCES payments(id)
);
CREATE INDEX IF NOT EXISTS idx_payment_refunds_deleted_at ON payment_refunds(deleted_at);
CREATE INDEX IF NOT EXISTS idx_payment_refunds_payment_id ON payment_refunds(payment_id);

-- 支付Webhook记录表
CREATE TABLE IF NOT EXISTS payment_webhooks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    event_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    resource_type VARCHAR(100),
    summary TEXT,
    resource_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data TEXT,
    raw_headers TEXT
);
CREATE INDEX IF NOT EXISTS idx_payment_webhooks_deleted_at ON payment_webhooks(deleted_at);
CREATE INDEX IF NOT EXISTS idx_payment_webhooks_event_type ON payment_webhooks(event_type);
CREATE INDEX IF NOT EXISTS idx_payment_webhooks_status ON payment_webhooks(status);

-- Stripe支付表
CREATE TABLE IF NOT EXISTS stripe_payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    payment_intent_id VARCHAR(100) UNIQUE,
    charge_id VARCHAR(100),
    amount INTEGER NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'usd',
    status VARCHAR(20),
    payment_status VARCHAR(50),
    customer_id VARCHAR(100),
    customer_email VARCHAR(255),
    description TEXT,
    receipt_url VARCHAR(500),
    metadata TEXT,
    user_id INTEGER,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_deleted_at ON stripe_payments(deleted_at);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_order_id ON stripe_payments(order_id);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_payment_intent_id ON stripe_payments(payment_intent_id);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_status ON stripe_payments(status);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_customer_id ON stripe_payments(customer_id);
CREATE INDEX IF NOT EXISTS idx_stripe_payments_user_id ON stripe_payments(user_id);

-- Stripe退款表
CREATE TABLE IF NOT EXISTS stripe_refunds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    payment_id INTEGER NOT NULL,
    refund_id VARCHAR(100) UNIQUE,
    charge_id VARCHAR(100),
    amount INTEGER NOT NULL,
    currency VARCHAR(10) DEFAULT 'usd',
    status VARCHAR(20) DEFAULT 'pending',
    reason VARCHAR(50),
    description TEXT,
    FOREIGN KEY (payment_id) REFERENCES stripe_payments(id)
);
CREATE INDEX IF NOT EXISTS idx_stripe_refunds_deleted_at ON stripe_refunds(deleted_at);
CREATE INDEX IF NOT EXISTS idx_stripe_refunds_payment_id ON stripe_refunds(payment_id);
CREATE INDEX IF NOT EXISTS idx_stripe_refunds_charge_id ON stripe_refunds(charge_id);

-- Stripe Webhook记录表
CREATE TABLE IF NOT EXISTS stripe_webhooks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    stripe_id VARCHAR(100) UNIQUE,
    type VARCHAR(100),
    data TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    error TEXT
);
CREATE INDEX IF NOT EXISTS idx_stripe_webhooks_deleted_at ON stripe_webhooks(deleted_at);
CREATE INDEX IF NOT EXISTS idx_stripe_webhooks_type ON stripe_webhooks(type);
CREATE INDEX IF NOT EXISTS idx_stripe_webhooks_status ON stripe_webhooks(status);

-- MoonPay交易表
CREATE TABLE IF NOT EXISTS moonpay_transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    transaction_id VARCHAR(100) NOT NULL UNIQUE,
    external_id VARCHAR(100),
    transaction_type VARCHAR(20),
    base_currency_amount REAL NOT NULL,
    base_currency_code VARCHAR(10) NOT NULL,
    quote_currency_amount REAL,
    quote_currency_code VARCHAR(20),
    currency_code VARCHAR(20) NOT NULL,
    wallet_address VARCHAR(255) NOT NULL,
    status VARCHAR(20),
    kyc_status VARCHAR(20) DEFAULT 'not_started',
    payment_method_type VARCHAR(20),
    fee_amount REAL,
    extra_fee_amount REAL,
    network_fee_amount REAL,
    customer_id VARCHAR(100),
    customer_email VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    redirect_url VARCHAR(500),
    widget_url VARCHAR(500),
    metadata TEXT,
    raw_data TEXT,
    user_id INTEGER,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_deleted_at ON moonpay_transactions(deleted_at);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_transaction_id ON moonpay_transactions(transaction_id);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_external_id ON moonpay_transactions(external_id);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_status ON moonpay_transactions(status);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_customer_id ON moonpay_transactions(customer_id);
CREATE INDEX IF NOT EXISTS idx_moonpay_transactions_user_id ON moonpay_transactions(user_id);

-- MoonPay Webhook记录表
CREATE TABLE IF NOT EXISTS moonpay_webhooks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    webhook_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    summary TEXT,
    transaction_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data TEXT,
    raw_headers TEXT
);
CREATE INDEX IF NOT EXISTS idx_moonpay_webhooks_deleted_at ON moonpay_webhooks(deleted_at);
CREATE INDEX IF NOT EXISTS idx_moonpay_webhooks_event_type ON moonpay_webhooks(event_type);
CREATE INDEX IF NOT EXISTS idx_moonpay_webhooks_transaction_id ON moonpay_webhooks(transaction_id);
CREATE INDEX IF NOT EXISTS idx_moonpay_webhooks_status ON moonpay_webhooks(status);

-- Coinbase支付链接表
CREATE TABLE IF NOT EXISTS coinbase_payment_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    link_id VARCHAR(100) NOT NULL UNIQUE,
    external_id VARCHAR(100),
    amount VARCHAR(50) NOT NULL,
    currency VARCHAR(10) NOT NULL,
    title VARCHAR(255),
    description TEXT,
    status VARCHAR(20),
    payment_status VARCHAR(20) DEFAULT 'pending',
    payment_url VARCHAR(500),
    redirect_url VARCHAR(500),
    cancel_url VARCHAR(500),
    expires_at DATETIME,
    name VARCHAR(255),
    email VARCHAR(255),
    metadata TEXT,
    raw_data TEXT,
    user_id INTEGER,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_deleted_at ON coinbase_payment_links(deleted_at);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_link_id ON coinbase_payment_links(link_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_external_id ON coinbase_payment_links(external_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_status ON coinbase_payment_links(status);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_payment_status ON coinbase_payment_links(payment_status);
CREATE INDEX IF NOT EXISTS idx_coinbase_payment_links_user_id ON coinbase_payment_links(user_id);

-- Coinbase订单表
CREATE TABLE IF NOT EXISTS coinbase_orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    client_order_id VARCHAR(100),
    external_id VARCHAR(100),
    product_id VARCHAR(20) NOT NULL,
    side VARCHAR(10) NOT NULL,
    order_type VARCHAR(20) NOT NULL,
    size VARCHAR(50),
    funds VARCHAR(50),
    limit_price VARCHAR(50),
    stop_price VARCHAR(50),
    filled_size VARCHAR(50) DEFAULT '0',
    average_fill_price VARCHAR(50),
    fill_fees VARCHAR(50) DEFAULT '0',
    status VARCHAR(20) NOT NULL,
    settled BOOLEAN DEFAULT 0,
    expired_at DATETIME,
    time_in_force VARCHAR(10),
    post_only BOOLEAN DEFAULT 0,
    metadata TEXT,
    raw_data TEXT,
    user_id INTEGER,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_deleted_at ON coinbase_orders(deleted_at);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_order_id ON coinbase_orders(order_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_client_order_id ON coinbase_orders(client_order_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_external_id ON coinbase_orders(external_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_product_id ON coinbase_orders(product_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_status ON coinbase_orders(status);
CREATE INDEX IF NOT EXISTS idx_coinbase_orders_user_id ON coinbase_orders(user_id);

-- Coinbase Webhook记录表
CREATE TABLE IF NOT EXISTS coinbase_webhooks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    webhook_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    summary TEXT,
    link_id VARCHAR(100),
    order_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data TEXT,
    raw_headers TEXT
);
CREATE INDEX IF NOT EXISTS idx_coinbase_webhooks_deleted_at ON coinbase_webhooks(deleted_at);
CREATE INDEX IF NOT EXISTS idx_coinbase_webhooks_event_type ON coinbase_webhooks(event_type);
CREATE INDEX IF NOT EXISTS idx_coinbase_webhooks_link_id ON coinbase_webhooks(link_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_webhooks_order_id ON coinbase_webhooks(order_id);
CREATE INDEX IF NOT EXISTS idx_coinbase_webhooks_status ON coinbase_webhooks(status);

-- =====================================================
-- 4. 加密货币交易所表
-- =====================================================

-- KuCoin订单表
CREATE TABLE IF NOT EXISTS kucoin_orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    client_order_id VARCHAR(100),
    symbol VARCHAR(50) NOT NULL,
    side VARCHAR(10) NOT NULL,
    type VARCHAR(20) NOT NULL,
    price REAL,
    size REAL NOT NULL,
    deal_size REAL,
    deal_funds REAL,
    fee REAL,
    fee_currency VARCHAR(20),
    stop_price REAL,
    time_in_force VARCHAR(10),
    status VARCHAR(20),
    kucoin_created_at INTEGER,
    kucoin_updated_at INTEGER,
    remark TEXT
);
CREATE INDEX IF NOT EXISTS idx_kucoin_orders_deleted_at ON kucoin_orders(deleted_at);
CREATE INDEX IF NOT EXISTS idx_kucoin_orders_order_id ON kucoin_orders(order_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_orders_client_order_id ON kucoin_orders(client_order_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_orders_symbol ON kucoin_orders(symbol);
CREATE INDEX IF NOT EXISTS idx_kucoin_orders_status ON kucoin_orders(status);

-- KuCoin成交记录表
CREATE TABLE IF NOT EXISTS kucoin_trades (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    trade_id VARCHAR(100) NOT NULL UNIQUE,
    order_id VARCHAR(100) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    side VARCHAR(10) NOT NULL,
    price REAL NOT NULL,
    size REAL NOT NULL,
    fee REAL,
    fee_currency VARCHAR(20),
    counter_order_id VARCHAR(100),
    force_taker BOOLEAN DEFAULT 0,
    liquidity VARCHAR(20),
    kucoin_created_at INTEGER
);
CREATE INDEX IF NOT EXISTS idx_kucoin_trades_deleted_at ON kucoin_trades(deleted_at);
CREATE INDEX IF NOT EXISTS idx_kucoin_trades_trade_id ON kucoin_trades(trade_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_trades_order_id ON kucoin_trades(order_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_trades_symbol ON kucoin_trades(symbol);

-- KuCoin账户表
CREATE TABLE IF NOT EXISTS kucoin_accounts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    account_id VARCHAR(100) NOT NULL UNIQUE,
    currency VARCHAR(20) NOT NULL,
    type VARCHAR(20) NOT NULL,
    balance REAL,
    available REAL,
    holds REAL,
    last_synced_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_kucoin_accounts_deleted_at ON kucoin_accounts(deleted_at);
CREATE INDEX IF NOT EXISTS idx_kucoin_accounts_account_id ON kucoin_accounts(account_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_accounts_currency ON kucoin_accounts(currency);
CREATE INDEX IF NOT EXISTS idx_kucoin_accounts_last_synced_at ON kucoin_accounts(last_synced_at);

-- KuCoin余额快照表
CREATE TABLE IF NOT EXISTS kucoin_balance_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    snapshot_id VARCHAR(100) NOT NULL UNIQUE,
    account_id VARCHAR(100),
    currency VARCHAR(20) NOT NULL,
    balance REAL,
    available REAL,
    holds REAL,
    snapshot_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kucoin_balance_snapshots_deleted_at ON kucoin_balance_snapshots(deleted_at);
CREATE INDEX IF NOT EXISTS idx_kucoin_balance_snapshots_snapshot_id ON kucoin_balance_snapshots(snapshot_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_balance_snapshots_account_id ON kucoin_balance_snapshots(account_id);
CREATE INDEX IF NOT EXISTS idx_kucoin_balance_snapshots_currency ON kucoin_balance_snapshots(currency);
CREATE INDEX IF NOT EXISTS idx_kucoin_balance_snapshots_snapshot_at ON kucoin_balance_snapshots(snapshot_at);

-- =====================================================
-- 5. 客服系统表
-- =====================================================

-- 客服会话表
CREATE TABLE IF NOT EXISTS css_sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id INTEGER,
    channel VARCHAR(50) NOT NULL,
    channel_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'active',
    assigned_to INTEGER,
    confidence REAL DEFAULT 0.8,
    message_count INTEGER DEFAULT 0,
    last_active_at DATETIME,
    transfer_reason VARCHAR(255),
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_css_sessions_user_id ON css_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_css_sessions_channel ON css_sessions(channel);
CREATE INDEX IF NOT EXISTS idx_css_sessions_status ON css_sessions(status);
CREATE INDEX IF NOT EXISTS idx_css_sessions_assigned_to ON css_sessions(assigned_to);
CREATE INDEX IF NOT EXISTS idx_css_sessions_last_active_at ON css_sessions(last_active_at);

-- 客服消息表
CREATE TABLE IF NOT EXISTS css_messages (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    tokens INTEGER DEFAULT 0,
    duration INTEGER,
    confidence REAL,
    document_refs TEXT,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_css_messages_session_id ON css_messages(session_id);
CREATE INDEX IF NOT EXISTS idx_css_messages_role ON css_messages(role);
CREATE INDEX IF NOT EXISTS idx_css_messages_created_at ON css_messages(created_at);

-- 知识库文档表
CREATE TABLE IF NOT EXISTS kb_documents (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    tags TEXT,
    content TEXT NOT NULL,
    file_url VARCHAR(500),
    file_type VARCHAR(50),
    file_size INTEGER,
    chunk_count INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'processing',
    version INTEGER DEFAULT 1,
    created_by INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_kb_documents_category ON kb_documents(category);
CREATE INDEX IF NOT EXISTS idx_kb_documents_status ON kb_documents(status);
CREATE INDEX IF NOT EXISTS idx_kb_documents_created_by ON kb_documents(created_by);
CREATE INDEX IF NOT EXISTS idx_kb_documents_created_at ON kb_documents(created_at);

-- 知识库文档分块表
CREATE TABLE IF NOT EXISTS kb_chunks (
    id VARCHAR(36) PRIMARY KEY,
    document_id VARCHAR(36) NOT NULL,
    chunk_order INTEGER NOT NULL,
    content TEXT NOT NULL,
    vector TEXT,
    token_count INTEGER DEFAULT 0,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (document_id) REFERENCES kb_documents(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_kb_chunks_document_id ON kb_chunks(document_id);
CREATE INDEX IF NOT EXISTS idx_kb_chunks_created_at ON kb_chunks(created_at);

-- 客服人员表
CREATE TABLE IF NOT EXISTS cs_agents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE,
    nickname VARCHAR(100),
    avatar TEXT,
    status VARCHAR(20) DEFAULT 'offline',
    max_concurrent INTEGER DEFAULT 5,
    current_sessions INTEGER DEFAULT 0,
    stats TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_cs_agents_status ON cs_agents(status);

-- 客服转接记录表
CREATE TABLE IF NOT EXISTS cs_transfers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id VARCHAR(36) NOT NULL,
    from_type VARCHAR(20) NOT NULL,
    from_id VARCHAR(100),
    to_type VARCHAR(20) NOT NULL,
    to_id VARCHAR(100),
    reason VARCHAR(255),
    transferred_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cs_transfers_session_id ON cs_transfers(session_id);
CREATE INDEX IF NOT EXISTS idx_cs_transfers_transferred_at ON cs_transfers(transferred_at);

-- 客服反馈表
CREATE TABLE IF NOT EXISTS css_feedback (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id VARCHAR(36) NOT NULL,
    message_id VARCHAR(36),
    rating INTEGER NOT NULL,
    comment TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_css_feedback_session_id ON css_feedback(session_id);
CREATE INDEX IF NOT EXISTS idx_css_feedback_message_id ON css_feedback(message_id);

-- =====================================================
-- 6. SEO相关表
-- =====================================================

-- 重定向表
CREATE TABLE IF NOT EXISTS redirects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    from_url VARCHAR(500) NOT NULL UNIQUE,
    to_url VARCHAR(500),
    status_code INTEGER DEFAULT 301,
    hit_count INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT 1
);
CREATE INDEX IF NOT EXISTS idx_redirects_deleted_at ON redirects(deleted_at);
CREATE INDEX IF NOT EXISTS idx_redirects_from_url ON redirects(from_url);

-- =====================================================
-- 7. 演示数据
-- =====================================================

-- 插入演示用户 (密码: admin123456)
-- bcrypt hash for "admin123456": $2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.
INSERT OR IGNORE INTO users (username, email, password, first_name, last_name, status) VALUES
('admin', 'admin@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Admin', 'User', 'active'),
('editor', 'editor@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Editor', 'User', 'active'),
('test', 'test@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Test', 'User', 'active');

-- 插入系统角色
INSERT OR IGNORE INTO roles (name, display_name, description, is_system) VALUES
('admin', '管理员', '系统管理员，拥有所有权限', 1),
('editor', '编辑', '内容编辑，可以管理文章和媒体', 0),
('author', '作者', '内容作者，可以撰写和管理自己的文章', 0);

-- 插入系统权限
INSERT OR IGNORE INTO permissions (name, display_name, resource, action, is_system) VALUES
('posts.create', '创建文章', 'posts', 'create', 1),
('posts.read', '查看文章', 'posts', 'read', 1),
('posts.update', '更新文章', 'posts', 'update', 1),
('posts.delete', '删除文章', 'posts', 'delete', 1),
('media.upload', '上传媒体', 'media', 'upload', 1),
('media.read', '查看媒体', 'media', 'read', 1),
('media.delete', '删除媒体', 'media', 'delete', 1),
('users.manage', '管理用户', 'users', 'manage', 1),
('settings.manage', '系统设置', 'settings', 'manage', 1);

-- 为管理员角色分配所有权限
INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin';

-- 为编辑角色分配文章和媒体权限
INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p 
WHERE r.name = 'editor' AND p.name IN ('posts.create', 'posts.read', 'posts.update', 'media.upload', 'media.read');

-- 将用户分配给角色
INSERT OR IGNORE INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'admin' AND r.name = 'admin';
INSERT OR IGNORE INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'editor' AND r.name = 'editor';

-- 插入示例分类
INSERT OR IGNORE INTO categories (name, slug, description, sort) VALUES
('技术文章', 'tech', '技术相关的文章', 1),
('产品更新', 'product', '产品更新和公告', 2),
('使用指南', 'tutorials', '产品使用教程', 3),
('行业资讯', 'news', '行业最新资讯', 4);

-- 插入示例标签
INSERT OR IGNORE INTO tags (name, slug, count) VALUES
('Vue', 'vue', 0),
('React', 'react', 0),
('Go', 'go', 0),
('Python', 'python', 0),
('AI', 'ai', 0);

-- 插入示例文章
INSERT OR IGNORE INTO posts (title, slug, content, excerpt, status, author_id, category_id, view_count, published_at) VALUES
('欢迎使用 AideCMS', 'welcome-aidecms', 
'# 欢迎使用 AideCMS\n\nAideCMS 是一个强大的AI辅助内容管理系统...', 
'欢迎使用 AideCMS，这是一个强大的AI辅助内容管理系统。', 
'published', 1, 2, 100, datetime('now')),
('Vue 3 完全指南', 'vue3-complete-guide',
'# Vue 3 完全指南\n\nVue 3 引入了许多新特性和改进...',
'深入学习 Vue 3 的新特性和最佳实践。',
'published', 1, 1, 250, datetime('now')),
('Go 语言并发编程', 'go-concurrency',
'# Go 语言并发编程\n\nGo 语言以其简洁的并发模型著称...',
'学习 Go 语言的协程和通道。',
'published', 2, 1, 180, datetime('now'));

-- 为文章添加标签
INSERT OR IGNORE INTO post_tags (post_id, tag_id) VALUES
(2, 1), (2, 4),
(3, 3);

-- 插入示例菜单
INSERT OR IGNORE INTO menus (name, title, url, position, sort, is_active) VALUES
('首页', 'Home', '/', 'header', 1, 1),
('文章', 'Articles', '/posts', 'header', 2, 1),
('关于', 'About', '/about', 'header', 3, 1),
('联系', 'Contact', '/contact', 'header', 4, 1),
('底部链接', 'Privacy Policy', '/privacy', 'footer', 1, 1),
('底部链接', 'Terms of Service', '/terms', 'footer', 2, 1);

-- 插入示例知识库文档
INSERT OR IGNORE INTO kb_documents (id, title, category, tags, content, status) VALUES
('doc-001', '产品介绍', '产品', '产品,介绍', 'AideCMS是一款AI辅助的内容管理系统，支持文章管理、媒体管理、SEO优化等功能。', 'ready'),
('doc-002', '快速开始指南', '教程', '教程,入门', '要开始使用AideCMS，请先完成注册和登录，然后您可以创建文章、上传媒体文件。', 'ready'),
('doc-003', '常见问题解答', 'FAQ', 'FAQ,问题', 'Q: 如何重置密码？ A: 在登录页面点击"忘记密码"即可重置。', 'ready');

-- 插入示例客服会话和消息
INSERT OR IGNORE INTO css_sessions (id, user_id, channel, status, message_count) VALUES
('session-001', 3, 'web', 'active', 2),
('session-002', NULL, 'web', 'closed', 4);

INSERT OR IGNORE INTO css_messages (id, session_id, role, content) VALUES
('msg-001', 'session-001', 'user', '你好，我想咨询一下产品功能'),
('msg-002', 'session-001', 'assistant', '您好！很高兴为您服务。请问有什么可以帮助您的？'),
('msg-003', 'session-002', 'user', '如何上传文件？'),
('msg-004', 'session-002', 'assistant', '您可以在媒体管理页面点击上传按钮来上传文件。'),
('msg-005', 'session-002', 'user', '支持哪些格式？'),
('msg-006', 'session-002', 'assistant', '我们支持图片、视频、音频、PDF等多种格式。');
