-- AideCMS PostgreSQL 数据库初始化脚本
-- PostgreSQL 13+

-- =====================================================
-- 1. 用户和权限相关表
-- =====================================================

-- 用户表
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    avatar TEXT,
    last_login TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active'
);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

-- 角色表
CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    name VARCHAR(50) NOT NULL UNIQUE,
    display_name VARCHAR(100),
    description TEXT,
    is_system BOOLEAN DEFAULT FALSE
);
CREATE INDEX idx_roles_deleted_at ON roles(deleted_at);

-- 权限表
CREATE TABLE permissions (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    name VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(100),
    description TEXT,
    resource VARCHAR(50),
    action VARCHAR(20),
    is_system BOOLEAN DEFAULT FALSE
);
CREATE INDEX idx_permissions_deleted_at ON permissions(deleted_at);

-- 角色权限关联表
CREATE TABLE role_permissions (
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- 用户角色关联表
CREATE TABLE user_roles (
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

-- =====================================================
-- 2. CMS内容管理表
-- =====================================================

-- 文章表
CREATE TABLE posts (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    title VARCHAR(200) NOT NULL,
    slug VARCHAR(200) NOT NULL UNIQUE,
    content TEXT,
    excerpt TEXT,
    featured_image VARCHAR(500),
    status VARCHAR(20) DEFAULT 'draft',
    author_id BIGINT NOT NULL,
    category_id BIGINT,
    view_count INTEGER DEFAULT 0,
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0,
    published_at TIMESTAMP,
    meta_title VARCHAR(200),
    meta_description TEXT,
    meta_keywords VARCHAR(500),
    CONSTRAINT fk_posts_author FOREIGN KEY (author_id) REFERENCES users(id),
    CONSTRAINT fk_posts_category FOREIGN KEY (category_id) REFERENCES categories(id)
);
CREATE INDEX idx_posts_deleted_at ON posts(deleted_at);
CREATE INDEX idx_posts_status ON posts(status);
CREATE INDEX idx_posts_author_id ON posts(author_id);
CREATE INDEX idx_posts_category_id ON posts(category_id);

-- 分类表
CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    parent_id BIGINT,
    sort INTEGER DEFAULT 0,
    image VARCHAR(500),
    meta_title VARCHAR(200),
    meta_description TEXT,
    CONSTRAINT fk_categories_parent FOREIGN KEY (parent_id) REFERENCES categories(id)
);
CREATE INDEX idx_categories_deleted_at ON categories(deleted_at);
CREATE INDEX idx_categories_parent_id ON categories(parent_id);

-- 标签表
CREATE TABLE tags (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    name VARCHAR(50) NOT NULL UNIQUE,
    slug VARCHAR(50) NOT NULL UNIQUE,
    count INTEGER DEFAULT 0
);
CREATE INDEX idx_tags_deleted_at ON tags(deleted_at);

-- 文章标签关联表
CREATE TABLE post_tags (
    post_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL,
    PRIMARY KEY (post_id, tag_id)
);

-- 媒体文件表
CREATE TABLE media (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    user_id BIGINT,
    file_name VARCHAR(255) NOT NULL,
    original_name VARCHAR(255),
    file_path VARCHAR(500) NOT NULL,
    file_url VARCHAR(500),
    file_size BIGINT,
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
    uploaded_at TIMESTAMP,
    CONSTRAINT fk_media_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_media_deleted_at ON media(deleted_at);
CREATE INDEX idx_media_user_id ON media(user_id);
CREATE INDEX idx_media_hash ON media(hash);

-- 评论表
CREATE TABLE comments (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    post_id BIGINT NOT NULL,
    user_id BIGINT,
    parent_id BIGINT DEFAULT 0,
    content TEXT NOT NULL,
    author_name VARCHAR(100),
    author_email VARCHAR(100),
    author_url VARCHAR(200),
    author_ip VARCHAR(45),
    user_agent VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending',
    rating INTEGER DEFAULT 0,
    is_anonymous BOOLEAN DEFAULT FALSE,
    CONSTRAINT fk_comments_post FOREIGN KEY (post_id) REFERENCES posts(id),
    CONSTRAINT fk_comments_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_comments_deleted_at ON comments(deleted_at);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_user_id ON comments(user_id);
CREATE INDEX idx_comments_parent_id ON comments(parent_id);
CREATE INDEX idx_comments_status ON comments(status);

-- 菜单表
CREATE TABLE menus (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    name VARCHAR(100) NOT NULL,
    title VARCHAR(200),
    url VARCHAR(500),
    icon VARCHAR(100),
    target VARCHAR(20) DEFAULT '_self',
    position VARCHAR(50) NOT NULL,
    parent_id BIGINT DEFAULT 0,
    sort INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    css_class VARCHAR(100),
    description VARCHAR(500)
);
CREATE INDEX idx_menus_deleted_at ON menus(deleted_at);

-- =====================================================
-- 3. 支付相关表
-- =====================================================

-- 通用支付表 (PayPal)
CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    paypal_order_id VARCHAR(100),
    amount DECIMAL(10,2) NOT NULL,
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
    metadata JSONB,
    user_id BIGINT,
    CONSTRAINT fk_payments_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_payments_deleted_at ON payments(deleted_at);
CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_paypal_order_id ON payments(paypal_order_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_user_id ON payments(user_id);

-- 退款记录表
CREATE TABLE payment_refunds (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    payment_id BIGINT NOT NULL,
    refund_id VARCHAR(100) UNIQUE,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(20) DEFAULT 'pending',
    reason TEXT,
    note TEXT,
    CONSTRAINT fk_payment_refunds_payment FOREIGN KEY (payment_id) REFERENCES payments(id)
);
CREATE INDEX idx_payment_refunds_deleted_at ON payment_refunds(deleted_at);
CREATE INDEX idx_payment_refunds_payment_id ON payment_refunds(payment_id);

-- 支付Webhook记录表
CREATE TABLE payment_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    event_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    resource_type VARCHAR(100),
    summary TEXT,
    resource_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data JSONB,
    raw_headers JSONB
);
CREATE INDEX idx_payment_webhooks_deleted_at ON payment_webhooks(deleted_at);
CREATE INDEX idx_payment_webhooks_event_type ON payment_webhooks(event_type);
CREATE INDEX idx_payment_webhooks_status ON payment_webhooks(status);

-- Stripe支付表
CREATE TABLE stripe_payments (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    payment_intent_id VARCHAR(100) UNIQUE,
    charge_id VARCHAR(100),
    amount BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'usd',
    status VARCHAR(20),
    payment_status VARCHAR(50),
    customer_id VARCHAR(100),
    customer_email VARCHAR(255),
    description TEXT,
    receipt_url VARCHAR(500),
    metadata JSONB,
    user_id BIGINT,
    CONSTRAINT fk_stripe_payments_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_stripe_payments_deleted_at ON stripe_payments(deleted_at);
CREATE INDEX idx_stripe_payments_order_id ON stripe_payments(order_id);
CREATE INDEX idx_stripe_payments_payment_intent_id ON stripe_payments(payment_intent_id);
CREATE INDEX idx_stripe_payments_status ON stripe_payments(status);
CREATE INDEX idx_stripe_payments_customer_id ON stripe_payments(customer_id);
CREATE INDEX idx_stripe_payments_user_id ON stripe_payments(user_id);

-- Stripe退款表
CREATE TABLE stripe_refunds (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    payment_id BIGINT NOT NULL,
    refund_id VARCHAR(100) UNIQUE,
    charge_id VARCHAR(100),
    amount BIGINT NOT NULL,
    currency VARCHAR(10) DEFAULT 'usd',
    status VARCHAR(20) DEFAULT 'pending',
    reason VARCHAR(50),
    description TEXT,
    CONSTRAINT fk_stripe_refunds_payment FOREIGN KEY (payment_id) REFERENCES stripe_payments(id)
);
CREATE INDEX idx_stripe_refunds_deleted_at ON stripe_refunds(deleted_at);
CREATE INDEX idx_stripe_refunds_payment_id ON stripe_refunds(payment_id);
CREATE INDEX idx_stripe_refunds_charge_id ON stripe_refunds(charge_id);

-- Stripe Webhook记录表
CREATE TABLE stripe_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    stripe_id VARCHAR(100) UNIQUE,
    type VARCHAR(100),
    data JSONB,
    status VARCHAR(20) DEFAULT 'pending',
    error TEXT
);
CREATE INDEX idx_stripe_webhooks_deleted_at ON stripe_webhooks(deleted_at);
CREATE INDEX idx_stripe_webhooks_type ON stripe_webhooks(type);
CREATE INDEX idx_stripe_webhooks_status ON stripe_webhooks(status);

-- MoonPay交易表
CREATE TABLE moonpay_transactions (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    transaction_id VARCHAR(100) NOT NULL UNIQUE,
    external_id VARCHAR(100),
    transaction_type VARCHAR(20),
    base_currency_amount DECIMAL(10,2) NOT NULL,
    base_currency_code VARCHAR(10) NOT NULL,
    quote_currency_amount DECIMAL(20,8),
    quote_currency_code VARCHAR(20),
    currency_code VARCHAR(20) NOT NULL,
    wallet_address VARCHAR(255) NOT NULL,
    status VARCHAR(20),
    kyc_status VARCHAR(20) DEFAULT 'not_started',
    payment_method_type VARCHAR(20),
    fee_amount DECIMAL(10,2),
    extra_fee_amount DECIMAL(10,2),
    network_fee_amount DECIMAL(20,8),
    customer_id VARCHAR(100),
    customer_email VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    redirect_url VARCHAR(500),
    widget_url VARCHAR(500),
    metadata JSONB,
    raw_data JSONB,
    user_id BIGINT,
    CONSTRAINT fk_moonpay_transactions_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_moonpay_transactions_deleted_at ON moonpay_transactions(deleted_at);
CREATE INDEX idx_moonpay_transactions_transaction_id ON moonpay_transactions(transaction_id);
CREATE INDEX idx_moonpay_transactions_external_id ON moonpay_transactions(external_id);
CREATE INDEX idx_moonpay_transactions_status ON moonpay_transactions(status);
CREATE INDEX idx_moonpay_transactions_customer_id ON moonpay_transactions(customer_id);
CREATE INDEX idx_moonpay_transactions_user_id ON moonpay_transactions(user_id);

-- MoonPay Webhook记录表
CREATE TABLE moonpay_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    webhook_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    summary TEXT,
    transaction_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data JSONB,
    raw_headers JSONB
);
CREATE INDEX idx_moonpay_webhooks_deleted_at ON moonpay_webhooks(deleted_at);
CREATE INDEX idx_moonpay_webhooks_event_type ON moonpay_webhooks(event_type);
CREATE INDEX idx_moonpay_webhooks_transaction_id ON moonpay_webhooks(transaction_id);
CREATE INDEX idx_moonpay_webhooks_status ON moonpay_webhooks(status);

-- Coinbase支付链接表
CREATE TABLE coinbase_payment_links (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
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
    expires_at TIMESTAMP,
    name VARCHAR(255),
    email VARCHAR(255),
    metadata JSONB,
    raw_data JSONB,
    user_id BIGINT,
    CONSTRAINT fk_coinbase_payment_links_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_coinbase_payment_links_deleted_at ON coinbase_payment_links(deleted_at);
CREATE INDEX idx_coinbase_payment_links_link_id ON coinbase_payment_links(link_id);
CREATE INDEX idx_coinbase_payment_links_external_id ON coinbase_payment_links(external_id);
CREATE INDEX idx_coinbase_payment_links_status ON coinbase_payment_links(status);
CREATE INDEX idx_coinbase_payment_links_payment_status ON coinbase_payment_links(payment_status);
CREATE INDEX idx_coinbase_payment_links_user_id ON coinbase_payment_links(user_id);

-- Coinbase订单表
CREATE TABLE coinbase_orders (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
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
    settled BOOLEAN DEFAULT FALSE,
    expired_at TIMESTAMP,
    time_in_force VARCHAR(10),
    post_only BOOLEAN DEFAULT FALSE,
    metadata JSONB,
    raw_data JSONB,
    user_id BIGINT,
    CONSTRAINT fk_coinbase_orders_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_coinbase_orders_deleted_at ON coinbase_orders(deleted_at);
CREATE INDEX idx_coinbase_orders_order_id ON coinbase_orders(order_id);
CREATE INDEX idx_coinbase_orders_client_order_id ON coinbase_orders(client_order_id);
CREATE INDEX idx_coinbase_orders_external_id ON coinbase_orders(external_id);
CREATE INDEX idx_coinbase_orders_product_id ON coinbase_orders(product_id);
CREATE INDEX idx_coinbase_orders_status ON coinbase_orders(status);
CREATE INDEX idx_coinbase_orders_user_id ON coinbase_orders(user_id);

-- Coinbase Webhook记录表
CREATE TABLE coinbase_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    webhook_id VARCHAR(100) UNIQUE,
    event_type VARCHAR(100),
    summary TEXT,
    link_id VARCHAR(100),
    order_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
    raw_data JSONB,
    raw_headers JSONB
);
CREATE INDEX idx_coinbase_webhooks_deleted_at ON coinbase_webhooks(deleted_at);
CREATE INDEX idx_coinbase_webhooks_event_type ON coinbase_webhooks(event_type);
CREATE INDEX idx_coinbase_webhooks_link_id ON coinbase_webhooks(link_id);
CREATE INDEX idx_coinbase_webhooks_order_id ON coinbase_webhooks(order_id);
CREATE INDEX idx_coinbase_webhooks_status ON coinbase_webhooks(status);

-- =====================================================
-- 4. 加密货币交易所表
-- =====================================================

-- KuCoin订单表
CREATE TABLE kucoin_orders (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    order_id VARCHAR(100) NOT NULL UNIQUE,
    client_order_id VARCHAR(100),
    symbol VARCHAR(50) NOT NULL,
    side VARCHAR(10) NOT NULL,
    type VARCHAR(20) NOT NULL,
    price DECIMAL(30,18),
    size DECIMAL(30,18) NOT NULL,
    deal_size DECIMAL(30,18),
    deal_funds DECIMAL(30,18),
    fee DECIMAL(30,18),
    fee_currency VARCHAR(20),
    stop_price DECIMAL(30,18),
    time_in_force VARCHAR(10),
    status VARCHAR(20),
    kucoin_created_at BIGINT,
    kucoin_updated_at BIGINT,
    remark TEXT
);
CREATE INDEX idx_kucoin_orders_deleted_at ON kucoin_orders(deleted_at);
CREATE INDEX idx_kucoin_orders_order_id ON kucoin_orders(order_id);
CREATE INDEX idx_kucoin_orders_client_order_id ON kucoin_orders(client_order_id);
CREATE INDEX idx_kucoin_orders_symbol ON kucoin_orders(symbol);
CREATE INDEX idx_kucoin_orders_status ON kucoin_orders(status);

-- KuCoin成交记录表
CREATE TABLE kucoin_trades (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    trade_id VARCHAR(100) NOT NULL UNIQUE,
    order_id VARCHAR(100) NOT NULL,
    symbol VARCHAR(50) NOT NULL,
    side VARCHAR(10) NOT NULL,
    price DECIMAL(30,18) NOT NULL,
    size DECIMAL(30,18) NOT NULL,
    fee DECIMAL(30,18),
    fee_currency VARCHAR(20),
    counter_order_id VARCHAR(100),
    force_taker BOOLEAN DEFAULT FALSE,
    liquidity VARCHAR(20),
    kucoin_created_at BIGINT
);
CREATE INDEX idx_kucoin_trades_deleted_at ON kucoin_trades(deleted_at);
CREATE INDEX idx_kucoin_trades_trade_id ON kucoin_trades(trade_id);
CREATE INDEX idx_kucoin_trades_order_id ON kucoin_trades(order_id);
CREATE INDEX idx_kucoin_trades_symbol ON kucoin_trades(symbol);

-- KuCoin账户表
CREATE TABLE kucoin_accounts (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    account_id VARCHAR(100) NOT NULL UNIQUE,
    currency VARCHAR(20) NOT NULL,
    type VARCHAR(20) NOT NULL,
    balance DECIMAL(30,18),
    available DECIMAL(30,18),
    holds DECIMAL(30,18),
    last_synced_at TIMESTAMP
);
CREATE INDEX idx_kucoin_accounts_deleted_at ON kucoin_accounts(deleted_at);
CREATE INDEX idx_kucoin_accounts_account_id ON kucoin_accounts(account_id);
CREATE INDEX idx_kucoin_accounts_currency ON kucoin_accounts(currency);
CREATE INDEX idx_kucoin_accounts_last_synced_at ON kucoin_accounts(last_synced_at);

-- KuCoin余额快照表
CREATE TABLE kucoin_balance_snapshots (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    snapshot_id VARCHAR(100) NOT NULL UNIQUE,
    account_id VARCHAR(100),
    currency VARCHAR(20) NOT NULL,
    balance DECIMAL(30,18),
    available DECIMAL(30,18),
    holds DECIMAL(30,18),
    snapshot_at TIMESTAMP NOT NULL
);
CREATE INDEX idx_kucoin_balance_snapshots_deleted_at ON kucoin_balance_snapshots(deleted_at);
CREATE INDEX idx_kucoin_balance_snapshots_snapshot_id ON kucoin_balance_snapshots(snapshot_id);
CREATE INDEX idx_kucoin_balance_snapshots_account_id ON kucoin_balance_snapshots(account_id);
CREATE INDEX idx_kucoin_balance_snapshots_currency ON kucoin_balance_snapshots(currency);
CREATE INDEX idx_kucoin_balance_snapshots_snapshot_at ON kucoin_balance_snapshots(snapshot_at);

-- =====================================================
-- 5. 客服系统表
-- =====================================================

-- 客服会话表
CREATE TABLE css_sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id BIGINT,
    channel VARCHAR(50) NOT NULL,
    channel_id VARCHAR(100),
    status VARCHAR(20) DEFAULT 'active',
    assigned_to BIGINT,
    confidence REAL DEFAULT 0.8,
    message_count INTEGER DEFAULT 0,
    last_active_at TIMESTAMP,
    transfer_reason VARCHAR(255),
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_css_sessions_user_id ON css_sessions(user_id);
CREATE INDEX idx_css_sessions_channel ON css_sessions(channel);
CREATE INDEX idx_css_sessions_status ON css_sessions(status);
CREATE INDEX idx_css_sessions_assigned_to ON css_sessions(assigned_to);
CREATE INDEX idx_css_sessions_last_active_at ON css_sessions(last_active_at);

-- 客服消息表
CREATE TABLE css_messages (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    tokens INTEGER DEFAULT 0,
    duration INTEGER,
    confidence REAL,
    document_refs TEXT,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_css_messages_session_id ON css_messages(session_id);
CREATE INDEX idx_css_messages_role ON css_messages(role);
CREATE INDEX idx_css_messages_created_at ON css_messages(created_at);

-- 知识库文档表
CREATE TABLE kb_documents (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    tags TEXT,
    content TEXT NOT NULL,
    file_url VARCHAR(500),
    file_type VARCHAR(50),
    file_size BIGINT,
    chunk_count INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'processing',
    version INTEGER DEFAULT 1,
    created_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_kb_documents_category ON kb_documents(category);
CREATE INDEX idx_kb_documents_status ON kb_documents(status);
CREATE INDEX idx_kb_documents_created_by ON kb_documents(created_by);
CREATE INDEX idx_kb_documents_created_at ON kb_documents(created_at);

-- 知识库文档分块表 (PostgreSQL 可使用 pgvector 扩展存储向量)
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE kb_chunks (
    id VARCHAR(36) PRIMARY KEY,
    document_id VARCHAR(36) NOT NULL,
    chunk_order INTEGER NOT NULL,
    content TEXT NOT NULL,
    vector VECTOR(1536),
    token_count INTEGER DEFAULT 0,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_kb_chunks_document FOREIGN KEY (document_id) REFERENCES kb_documents(id) ON DELETE CASCADE
);
CREATE INDEX idx_kb_chunks_document_id ON kb_chunks(document_id);
CREATE INDEX idx_kb_chunks_created_at ON kb_chunks(created_at);

-- 客服人员表
CREATE TABLE cs_agents (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    nickname VARCHAR(100),
    avatar TEXT,
    status VARCHAR(20) DEFAULT 'offline',
    max_concurrent INTEGER DEFAULT 5,
    current_sessions INTEGER DEFAULT 0,
    stats TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_cs_agents_user FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX idx_cs_agents_status ON cs_agents(status);

-- 客服转接记录表
CREATE TABLE cs_transfers (
    id BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    from_type VARCHAR(20) NOT NULL,
    from_id VARCHAR(100),
    to_type VARCHAR(20) NOT NULL,
    to_id VARCHAR(100),
    reason VARCHAR(255),
    transferred_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_cs_transfers_session_id ON cs_transfers(session_id);
CREATE INDEX idx_cs_transfers_transferred_at ON cs_transfers(transferred_at);

-- 客服反馈表
CREATE TABLE css_feedback (
    id BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    message_id VARCHAR(36),
    rating INTEGER NOT NULL,
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_css_feedback_session_id ON css_feedback(session_id);
CREATE INDEX idx_css_feedback_message_id ON css_feedback(message_id);

-- =====================================================
-- 6. SEO相关表
-- =====================================================

-- 重定向表
CREATE TABLE redirects (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    from_url VARCHAR(500) NOT NULL UNIQUE,
    to_url VARCHAR(500),
    status_code INTEGER DEFAULT 301,
    hit_count INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE
);
CREATE INDEX idx_redirects_deleted_at ON redirects(deleted_at);
CREATE INDEX idx_redirects_from_url ON redirects(from_url);

-- =====================================================
-- 7. 演示数据
-- =====================================================

-- 插入演示用户 (密码: admin123456)
-- bcrypt hash for "admin123456": $2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.
INSERT INTO users (username, email, password, first_name, last_name, status) VALUES
('admin', 'admin@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Admin', 'User', 'active'),
('editor', 'editor@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Editor', 'User', 'active'),
('test', 'test@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Test', 'User', 'active')
ON CONFLICT (username) DO UPDATE SET password = EXCLUDED.password;

-- 插入系统角色
INSERT INTO roles (name, display_name, description, is_system) VALUES
('admin', '管理员', '系统管理员，拥有所有权限', TRUE),
('editor', '编辑', '内容编辑，可以管理文章和媒体', FALSE),
('author', '作者', '内容作者，可以撰写和管理自己的文章', FALSE)
ON CONFLICT (name) DO NOTHING;

-- 插入系统权限
INSERT INTO permissions (name, display_name, resource, action, is_system) VALUES
('posts.create', '创建文章', 'posts', 'create', TRUE),
('posts.read', '查看文章', 'posts', 'read', TRUE),
('posts.update', '更新文章', 'posts', 'update', TRUE),
('posts.delete', '删除文章', 'posts', 'delete', TRUE),
('media.upload', '上传媒体', 'media', 'upload', TRUE),
('media.read', '查看媒体', 'media', 'read', TRUE),
('media.delete', '删除媒体', 'media', 'delete', TRUE),
('users.manage', '管理用户', 'users', 'manage', TRUE),
('settings.manage', '系统设置', 'settings', 'manage', TRUE)
ON CONFLICT (name) DO NOTHING;

-- 为管理员角色分配所有权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin' AND p.is_system = TRUE
ON CONFLICT DO NOTHING;

-- 为编辑角色分配文章和媒体权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p 
WHERE r.name = 'editor' AND p.name IN ('posts.create', 'posts.read', 'posts.update', 'media.upload', 'media.read')
ON CONFLICT DO NOTHING;

-- 将用户分配给角色
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'admin' AND r.name = 'admin'
ON CONFLICT DO NOTHING;
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'editor' AND r.name = 'editor'
ON CONFLICT DO NOTHING;

-- 插入示例分类
INSERT INTO categories (name, slug, description, sort) VALUES
('技术文章', 'tech', '技术相关的文章', 1),
('产品更新', 'product', '产品更新和公告', 2),
('使用指南', 'tutorials', '产品使用教程', 3),
('行业资讯', 'news', '行业最新资讯', 4)
ON CONFLICT (slug) DO NOTHING;

-- 插入示例标签
INSERT INTO tags (name, slug, count) VALUES
('Vue', 'vue', 0),
('React', 'react', 0),
('Go', 'go', 0),
('Python', 'python', 0),
('AI', 'ai', 0)
ON CONFLICT (slug) DO NOTHING;

-- 插入示例文章
INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id, view_count, published_at) VALUES
('欢迎使用 AideCMS', 'welcome-aidecms', 
'# 欢迎使用 AideCMS

AideCMS 是一个强大的AI辅助内容管理系统，支持文章管理、媒体管理、智能客服等功能。', 
'欢迎使用 AideCMS，这是一个强大的AI辅助内容管理系统。', 
'published', 1, 2, 100, CURRENT_TIMESTAMP),
('Vue 3 完全指南', 'vue3-complete-guide',
'# Vue 3 完全指南

Vue 3 引入了许多新特性和改进，包括组合式API、Teleport、Suspense等。',
'深入学习 Vue 3 的新特性和最佳实践。',
'published', 1, 1, 250, CURRENT_TIMESTAMP),
('Go 语言并发编程', 'go-concurrency',
'# Go 语言并发编程

Go 语言以其简洁的并发模型著称，通过goroutine和channel可以轻松实现高并发。',
'学习 Go 语言的协程和通道。',
'published', 2, 1, 180, CURRENT_TIMESTAMP)
ON CONFLICT (slug) DO NOTHING;

-- 为文章添加标签
INSERT INTO post_tags (post_id, tag_id) VALUES
((SELECT id FROM posts WHERE slug = 'vue3-complete-guide'), (SELECT id FROM tags WHERE slug = 'vue')),
((SELECT id FROM posts WHERE slug = 'vue3-complete-guide'), (SELECT id FROM tags WHERE slug = 'python')),
((SELECT id FROM posts WHERE slug = 'go-concurrency'), (SELECT id FROM tags WHERE slug = 'go'))
ON CONFLICT DO NOTHING;

-- 插入示例菜单
INSERT INTO menus (name, title, url, position, sort, is_active) VALUES
('首页', 'Home', '/', 'header', 1, TRUE),
('文章', 'Articles', '/posts', 'header', 2, TRUE),
('关于', 'About', '/about', 'header', 3, TRUE),
('联系', 'Contact', '/contact', 'header', 4, TRUE),
('隐私政策', 'Privacy Policy', '/privacy', 'footer', 1, TRUE),
('服务条款', 'Terms of Service', '/terms', 'footer', 2, TRUE);

-- 插入示例知识库文档
INSERT INTO kb_documents (id, title, category, tags, content, status) VALUES
('doc-001', '产品介绍', '产品', '产品,介绍', 'AideCMS是一款AI辅助的内容管理系统，支持文章管理、媒体管理、SEO优化等功能。', 'ready'),
('doc-002', '快速开始指南', '教程', '教程,入门', '要开始使用AideCMS，请先完成注册和登录，然后您可以创建文章、上传媒体文件。', 'ready'),
('doc-003', '常见问题解答', 'FAQ', 'FAQ,问题', 'Q: 如何重置密码？ A: 在登录页面点击"忘记密码"即可重置。', 'ready')
ON CONFLICT (id) DO NOTHING;

-- 插入示例客服会话和消息
INSERT INTO css_sessions (id, user_id, channel, status, message_count) VALUES
('session-001', 3, 'web', 'active', 2),
('session-002', NULL, 'web', 'closed', 4)
ON CONFLICT (id) DO NOTHING;

INSERT INTO css_messages (id, session_id, role, content) VALUES
('msg-001', 'session-001', 'user', '你好，我想咨询一下产品功能'),
('msg-002', 'session-001', 'assistant', '您好！很高兴为您服务。请问有什么可以帮助您的？'),
('msg-003', 'session-002', 'user', '如何上传文件？'),
('msg-004', 'session-002', 'assistant', '您可以在媒体管理页面点击上传按钮来上传文件。'),
('msg-005', 'session-002', 'user', '支持哪些格式？'),
('msg-006', 'session-002', 'assistant', '我们支持图片、视频、音频、PDF等多种格式。')
ON CONFLICT (id) DO NOTHING;

-- =====================================================
-- 8. 函数和触发器
-- =====================================================

-- 自动更新 updated_at 字段的函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为需要自动更新 updated_at 的表创建触发器
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_roles_updated_at BEFORE UPDATE ON roles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_permissions_updated_at BEFORE UPDATE ON permissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_posts_updated_at BEFORE UPDATE ON posts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_categories_updated_at BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_tags_updated_at BEFORE UPDATE ON tags
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_media_updated_at BEFORE UPDATE ON media
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_comments_updated_at BEFORE UPDATE ON comments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_menus_updated_at BEFORE UPDATE ON menus
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_payments_updated_at BEFORE UPDATE ON payments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stripe_payments_updated_at BEFORE UPDATE ON stripe_payments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_css_sessions_updated_at BEFORE UPDATE ON css_sessions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_kb_documents_updated_at BEFORE UPDATE ON kb_documents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_cs_agents_updated_at BEFORE UPDATE ON cs_agents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_redirects_updated_at BEFORE UPDATE ON redirects
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
