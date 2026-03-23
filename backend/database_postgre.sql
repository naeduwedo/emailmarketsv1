-- AideCMS PostgreSQL Database Schema
-- Generated based on GORM models
-- PostgreSQL 15+

-- MIGRATION: If upgrading from previous version, run this to fix avatar field:
-- ALTER TABLE users ALTER COLUMN avatar TYPE TEXT;
-- ALTER TABLE cs_agents ALTER COLUMN avatar TYPE TEXT;

-- Enable pgvector extension for vector search (optional, skip if not available)
-- CREATE EXTENSION IF NOT EXISTS vector;

-- Users table
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(100) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    avatar TEXT,
    last_login TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active'
);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- Roles table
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

-- Permissions table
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

-- Role permissions junction table
CREATE TABLE role_permissions (
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- User roles junction table
CREATE TABLE user_roles (
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

-- Categories table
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
    meta_description TEXT
);
CREATE INDEX idx_categories_deleted_at ON categories(deleted_at);
CREATE INDEX idx_categories_parent_id ON categories(parent_id);

-- Tags table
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

-- Post tags junction table
CREATE TABLE post_tags (
    post_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL,
    PRIMARY KEY (post_id, tag_id)
);

-- Posts table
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
    meta_keywords VARCHAR(500)
);
CREATE INDEX idx_posts_deleted_at ON posts(deleted_at);
CREATE INDEX idx_posts_status ON posts(status);
CREATE INDEX idx_posts_author_id ON posts(author_id);
CREATE INDEX idx_posts_category_id ON posts(category_id);

-- Media table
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
    uploaded_at TIMESTAMP
);
CREATE INDEX idx_media_deleted_at ON media(deleted_at);
CREATE INDEX idx_media_user_id ON media(user_id);

-- Comments table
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
    is_anonymous BOOLEAN DEFAULT FALSE
);
CREATE INDEX idx_comments_deleted_at ON comments(deleted_at);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_user_id ON comments(user_id);
CREATE INDEX idx_comments_parent_id ON comments(parent_id);
CREATE INDEX idx_comments_status ON comments(status);

-- Menus table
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
CREATE INDEX idx_menus_position ON menus(position);

-- Payments table
CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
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
    user_id BIGINT
);
CREATE INDEX idx_payments_deleted_at ON payments(deleted_at);
CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);

-- Payment refunds table
CREATE TABLE payment_refunds (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    payment_id BIGINT NOT NULL,
    refund_id VARCHAR(100) UNIQUE,
    amount REAL NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(20) DEFAULT 'pending',
    reason TEXT,
    note TEXT
);
CREATE INDEX idx_payment_refunds_payment_id ON payment_refunds(payment_id);

-- Payment webhooks table
CREATE TABLE payment_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    event_type VARCHAR(100),
    payload TEXT,
    processed BOOLEAN DEFAULT FALSE
);

-- Stripe payments table
CREATE TABLE stripe_payments (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    payment_intent_id VARCHAR(100) UNIQUE,
    amount BIGINT,
    currency VARCHAR(10) DEFAULT 'usd',
    status VARCHAR(50),
    customer_id VARCHAR(100),
    email VARCHAR(255),
    description TEXT,
    metadata TEXT,
    user_id BIGINT
);
CREATE INDEX idx_stripe_payments_payment_intent_id ON stripe_payments(payment_intent_id);

-- Stripe refunds table
CREATE TABLE stripe_refunds (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    stripe_refund_id VARCHAR(100) UNIQUE,
    payment_id BIGINT,
    amount BIGINT,
    status VARCHAR(50),
    reason TEXT
);
CREATE INDEX idx_stripe_refunds_payment_id ON stripe_refunds(payment_id);

-- Stripe webhooks table
CREATE TABLE stripe_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    event_type VARCHAR(100),
    payload TEXT,
    processed BOOLEAN DEFAULT FALSE
);

-- MoonPay transactions table
CREATE TABLE moonpay_transactions (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    moonpay_id VARCHAR(100) UNIQUE,
    order_id VARCHAR(100),
    amount BIGINT,
    currency VARCHAR(10),
    status VARCHAR(50),
    customer_id VARCHAR(100),
    email VARCHAR(255),
    metadata TEXT
);
CREATE INDEX idx_moonpay_transactions_moonpay_id ON moonpay_transactions(moonpay_id);

-- MoonPay webhooks table
CREATE TABLE moonpay_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    event_type VARCHAR(100),
    payload TEXT,
    processed BOOLEAN DEFAULT FALSE
);

-- Coinbase payment links table
CREATE TABLE coinbase_payment_links (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    coinbase_id VARCHAR(100) UNIQUE,
    name VARCHAR(255),
    amount BIGINT,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(50),
    description TEXT,
    metadata TEXT
);
CREATE INDEX idx_coinbase_payment_links_coinbase_id ON coinbase_payment_links(coinbase_id);

-- Coinbase orders table
CREATE TABLE coinbase_orders (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    coinbase_order_id VARCHAR(100) UNIQUE,
    payment_link_id BIGINT,
    amount BIGINT,
    currency VARCHAR(10) DEFAULT 'USD',
    status VARCHAR(50),
    customer_id VARCHAR(100),
    email VARCHAR(255),
    metadata TEXT
);
CREATE INDEX idx_coinbase_orders_coinbase_order_id ON coinbase_orders(coinbase_order_id);

-- Coinbase webhooks table
CREATE TABLE coinbase_webhooks (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    event_type VARCHAR(100),
    payload TEXT,
    processed BOOLEAN DEFAULT FALSE
);

-- KuCoin accounts table
CREATE TABLE kucoin_accounts (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    account_id VARCHAR(100) UNIQUE,
    currency VARCHAR(20),
    balance DECIMAL(20, 8),
    available DECIMAL(20, 8),
    hold DECIMAL(20, 8),
    type VARCHAR(20)
);
CREATE INDEX idx_kucoin_accounts_account_id ON kucoin_accounts(account_id);

-- KuCoin orders table
CREATE TABLE kucoin_orders (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    order_id VARCHAR(100) UNIQUE,
    client_order_id VARCHAR(100),
    symbol VARCHAR(20),
    side VARCHAR(10),
    order_type VARCHAR(20),
    order_price DECIMAL(20, 8),
    size DECIMAL(20, 8),
    status VARCHAR(20),
    filled_size DECIMAL(20, 8),
    filled_amount DECIMAL(20, 8)
);
CREATE INDEX idx_kucoin_orders_order_id ON kucoin_orders(order_id);
CREATE INDEX idx_kucoin_orders_symbol ON kucoin_orders(symbol);

-- KuCoin trades table
CREATE TABLE kucoin_trades (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    trade_id VARCHAR(100) UNIQUE,
    order_id VARCHAR(100),
    symbol VARCHAR(20),
    side VARCHAR(10),
    price DECIMAL(20, 8),
    size DECIMAL(20, 8),
    funds DECIMAL(20, 8)
);
CREATE INDEX idx_kucoin_trades_order_id ON kucoin_trades(order_id);

-- KuCoin balance snapshots table
CREATE TABLE kucoin_balance_snapshots (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    account_id VARCHAR(100),
    currency VARCHAR(20),
    balance DECIMAL(20, 8),
    available DECIMAL(20, 8),
    hold DECIMAL(20, 8)
);

-- CSS Sessions table
CREATE TABLE css_sessions (
    id VARCHAR(36) PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    session_id VARCHAR(100) UNIQUE,
    user_id BIGINT,
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    status VARCHAR(20) DEFAULT 'active',
    last_message_at TIMESTAMP,
    agent_id BIGINT,
    category VARCHAR(100),
    is_resolved BOOLEAN DEFAULT FALSE,
    rating INTEGER,
    feedback TEXT,
    assigned_to BIGINT,
    confidence REAL DEFAULT 0.8,
    message_count INTEGER DEFAULT 0,
    last_active_at TIMESTAMP,
    transfer_reason VARCHAR(255),
    metadata TEXT,
    channel VARCHAR(50) NOT NULL DEFAULT 'web',
    channel_id VARCHAR(100)
);
CREATE INDEX idx_css_sessions_session_id ON css_sessions(session_id);
CREATE INDEX idx_css_sessions_user_id ON css_sessions(user_id);
CREATE INDEX idx_css_sessions_status ON css_sessions(status);

-- CSS Messages table
CREATE TABLE css_messages (
    id VARCHAR(36) PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    session_id VARCHAR(100),
    role VARCHAR(20),
    content TEXT,
    tokens INTEGER DEFAULT 0,
    confidence REAL,
    metadata TEXT,
    is_transfer BOOLEAN DEFAULT FALSE,
    transfer_reason VARCHAR(255),
    document_refs TEXT,
    duration INTEGER
);
CREATE INDEX idx_css_messages_session_id ON css_messages(session_id);

-- KB Documents table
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

-- KB Chunks table
CREATE TABLE kb_chunks (
    id VARCHAR(36) PRIMARY KEY,
    document_id VARCHAR(36) NOT NULL,
    chunk_order INTEGER NOT NULL,
    content TEXT NOT NULL,
    vector TEXT,
    token_count INTEGER DEFAULT 0,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_kb_chunks_document FOREIGN KEY (document_id) REFERENCES kb_documents(id) ON DELETE CASCADE
);
CREATE INDEX idx_kb_chunks_document_id ON kb_chunks(document_id);
CREATE INDEX idx_kb_chunks_created_at ON kb_chunks(created_at);

-- CS Agents table
CREATE TABLE cs_agents (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    nickname VARCHAR(100),
    avatar TEXT,
    status VARCHAR(20) DEFAULT 'offline',
    max_concurrent INTEGER DEFAULT 5,
    current_sessions INTEGER DEFAULT 0,
    stats TEXT
);
CREATE INDEX idx_cs_agents_status ON cs_agents(status);
CREATE INDEX idx_cs_agents_user_id ON cs_agents(user_id);

-- CS Transfers table
CREATE TABLE cs_transfers (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    session_id VARCHAR(100),
    from_type VARCHAR(20),
    from_id BIGINT,
    to_type VARCHAR(20),
    to_id BIGINT,
    reason TEXT,
    transferred_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_cs_transfers_session_id ON cs_transfers(session_id);

-- CSS Feedback table
CREATE TABLE css_feedback (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    session_id VARCHAR(100),
    message_id VARCHAR(100),
    rating INTEGER,
    comment TEXT
);
CREATE INDEX idx_css_feedback_session_id ON css_feedback(session_id);
CREATE INDEX idx_css_feedback_message_id ON css_feedback(message_id);

-- Redirects table
CREATE TABLE redirects (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    from_url VARCHAR(500) NOT NULL UNIQUE,
    to_url VARCHAR(500) NOT NULL,
    status_code INTEGER DEFAULT 301,
    hit_count INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE
);
CREATE INDEX idx_redirects_from_url ON redirects(from_url);
CREATE INDEX idx_redirects_deleted_at ON redirects(deleted_at);

-- =====================================================
-- 7. 邮件订阅表
-- =====================================================

-- 邮件订阅表
CREATE TABLE mail_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(20) DEFAULT 'active',
    source VARCHAR(50),
    confirmed BOOLEAN DEFAULT FALSE,
    confirmed_at TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_mail_subscriptions_email ON mail_subscriptions(email);
CREATE INDEX idx_mail_subscriptions_status ON mail_subscriptions(status);

-- 邮件订阅历史记录表
CREATE TABLE mail_subscription_histories (
    id BIGSERIAL PRIMARY KEY,
    subscription_id BIGINT NOT NULL,
    action VARCHAR(50) NOT NULL,
    old_status VARCHAR(20),
    new_status VARCHAR(20),
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    reason VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_mail_subscription_histories_subscription_id ON mail_subscription_histories(subscription_id);

-- =====================================================
-- 8. 操作日志表
-- =====================================================

CREATE TABLE operation_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT,
    username VARCHAR(100),
    module VARCHAR(50),
    action VARCHAR(50),
    resource_type VARCHAR(50),
    resource_id VARCHAR(100),
    description TEXT,
    request_method VARCHAR(10),
    request_path VARCHAR(500),
    request_ip VARCHAR(45),
    user_agent VARCHAR(500),
    status_code INTEGER,
    error_message TEXT,
    old_value JSON,
    new_value JSON,
    duration INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_operation_logs_user_id ON operation_logs(user_id);
CREATE INDEX idx_operation_logs_module ON operation_logs(module);
CREATE INDEX idx_operation_logs_action ON operation_logs(action);
CREATE INDEX idx_operation_logs_resource_id ON operation_logs(resource_id);
CREATE INDEX idx_operation_logs_created_at ON operation_logs(created_at);

-- =====================================================
-- DATA
-- =====================================================

-- Insert demo users (password for all: admin123456)
-- bcrypt hash for "admin123456": $2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.
INSERT INTO users (username, email, password, first_name, last_name, status)
VALUES
    ('admin', 'admin@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Admin', 'User', 'active'),
    ('editor', 'editor@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Editor', 'User', 'active'),
    ('test', 'test@example.com', '$2a$10$IJb5rVl/0ZJgr.v7AVNQPei8HsAXDj7MgMPrPHcxCjJZqEYREn5g.', 'Test', 'User', 'active')
ON CONFLICT (username) DO UPDATE SET password = EXCLUDED.password;

-- Insert default roles
INSERT INTO roles (name, display_name, description, is_system) VALUES
('admin', 'Administrator', 'System administrator with full access', TRUE),
('editor', 'Editor', 'Content editor with publishing permissions', FALSE),
('user', 'User', 'Regular user with basic access', FALSE)
ON CONFLICT (name) DO NOTHING;

-- Insert default permissions
INSERT INTO permissions (name, display_name, description, resource, action, is_system) VALUES 
('create_posts', 'Create Posts', 'Create new blog posts', 'posts', 'create', TRUE),
('edit_posts', 'Edit Posts', 'Edit existing posts', 'posts', 'edit', FALSE),
('delete_posts', 'Delete Posts', 'Delete posts', 'posts', 'delete', FALSE),
('publish_posts', 'Publish Posts', 'Publish posts', 'posts', 'publish', FALSE),
('manage_categories', 'Manage Categories', 'Manage post categories', 'categories', 'manage', FALSE),
('manage_media', 'Manage Media', 'Upload and manage media files', 'media', 'manage', FALSE),
('manage_users', 'Manage Users', 'Manage system users', 'users', 'manage', FALSE),
('manage_settings', 'Manage Settings', 'Manage system settings', 'settings', 'manage', FALSE);

-- Assign roles to users
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'admin' AND r.name = 'admin'
ON CONFLICT DO NOTHING;
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'editor' AND r.name = 'editor'
ON CONFLICT DO NOTHING;

-- Assign permissions to admin role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- Assign permissions to editor role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'editor' AND p.name IN ('posts.create', 'posts.read', 'posts.update', 'media.upload', 'media.read')
ON CONFLICT DO NOTHING;

-- Insert default categories
INSERT INTO categories (name, slug, description, sort) VALUES 
('Technology', 'tech', 'Technology related articles', 1),
('Product Updates', 'product', 'Product updates and announcements', 2),
('Tutorials', 'tutorials', 'How-to guides and tutorials', 3),
('News', 'news', 'Latest news and announcements', 4);

-- Insert default tags
INSERT INTO tags (name, slug) VALUES 
('Vue', 'vue'),
('React', 'react'),
('Go', 'go'),
('Python', 'python'),
('AI', 'ai');

-- Insert default menus
INSERT INTO menus (name, title, url, position, sort, is_active) VALUES 
('Home', 'Home', '/', 'header', 1, TRUE),
('Articles', 'Articles', '/posts', 'header', 2, TRUE),
('About', 'About', '/about', 'header', 3, TRUE),
('Contact', 'Contact', '/contact', 'header', 4, TRUE),
('Privacy Policy', 'Privacy Policy', '/privacy', 'footer', 1, TRUE),
('Terms of Service', 'Terms of Service', '/terms', 'footer', 2, TRUE);

-- Insert default posts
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

-- Insert post tags
INSERT INTO post_tags (post_id, tag_id) VALUES
((SELECT id FROM posts WHERE slug = 'vue3-complete-guide'), (SELECT id FROM tags WHERE slug = 'vue')),
((SELECT id FROM posts WHERE slug = 'vue3-complete-guide'), (SELECT id FROM tags WHERE slug = 'python')),
((SELECT id FROM posts WHERE slug = 'go-concurrency'), (SELECT id FROM tags WHERE slug = 'go'))
ON CONFLICT DO NOTHING;

-- Insert default KB documents
INSERT INTO kb_documents (id, title, category, tags, content, status) VALUES
('doc-001', '产品介绍', '产品', '产品,介绍', 'AideCMS是一款AI辅助的内容管理系统，支持文章管理、媒体管理、SEO优化等功能。', 'ready'),
('doc-002', '快速开始指南', '教程', '教程,入门', '要开始使用AideCMS，请先完成注册和登录，然后您可以创建文章、上传媒体文件。', 'ready'),
('doc-003', '常见问题解答', 'FAQ', 'FAQ,问题', 'Q: 如何重置密码？ A: 在登录页面点击"忘记密码"即可重置。', 'ready')
ON CONFLICT (id) DO NOTHING;

-- Insert demo CSS sessions
INSERT INTO css_sessions (id, user_id, channel, status, message_count, last_active_at)
VALUES
    ('session-001', 3, 'web', 'active', 2, CURRENT_TIMESTAMP),
    ('session-002', NULL, 'web', 'closed', 4, CURRENT_TIMESTAMP - INTERVAL '1 day')
ON CONFLICT (id) DO NOTHING;

-- Insert demo CSS messages
INSERT INTO css_messages (id, session_id, role, content, created_at) VALUES
    ('msg-001', 'session-001', 'user', '你好，我想咨询一下产品功能', CURRENT_TIMESTAMP),
    ('msg-002', 'session-001', 'assistant', '您好！很高兴为您服务。请问有什么可以帮助您的？', CURRENT_TIMESTAMP + INTERVAL '1 minute'),
    ('msg-003', 'session-002', 'user', '如何上传文件？', CURRENT_TIMESTAMP - INTERVAL '1 day'),
    ('msg-004', 'session-002', 'assistant', '您可以在媒体管理页面点击上传按钮来上传文件。', CURRENT_TIMESTAMP - INTERVAL '1 day' + INTERVAL '1 minute'),
    ('msg-005', 'session-002', 'user', '支持哪些格式？', CURRENT_TIMESTAMP - INTERVAL '1 day' + INTERVAL '2 minutes'),
    ('msg-006', 'session-002', 'assistant', '我们支持图片、视频、音频、PDF等多种格式。', CURRENT_TIMESTAMP - INTERVAL '1 day' + INTERVAL '3 minutes')
ON CONFLICT (id) DO NOTHING;

-- Insert demo mail subscriptions
INSERT INTO mail_subscriptions (email, status, source, confirmed) VALUES
    ('subscriber@example.com', 'active', 'website', TRUE),
    ('newsletter@example.com', 'active', 'newsletter', TRUE),
    ('user@example.com', 'active', 'website', FALSE)
ON CONFLICT (email) DO NOTHING;

-- Insert demo operation logs
INSERT INTO operation_logs (user_id, username, module, action, resource_type, resource_id, description, request_method, request_path, status_code, created_at) VALUES
    (1, 'admin', 'auth', 'login', 'user', '1', 'User login', 'POST', '/api/login', 200, CURRENT_TIMESTAMP),
    (1, 'admin', 'posts', 'create', 'post', '1', 'Created post', 'POST', '/api/cms/posts', 201, CURRENT_TIMESTAMP),
    (1, 'admin', 'posts', 'publish', 'post', '1', 'Published post', 'POST', '/api/cms/posts/1/publish', 200, CURRENT_TIMESTAMP - INTERVAL '1 hour'),
    (2, 'editor', 'posts', 'update', 'post', '2', 'Updated post', 'PUT', '/api/cms/posts/2', 200, CURRENT_TIMESTAMP - INTERVAL '2 hours')
ON CONFLICT DO NOTHING;