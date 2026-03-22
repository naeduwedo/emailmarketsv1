-- AideCMS CSS/RAG System Database Schema
-- Version: 2026-03-22
-- Description: Knowledge Base, RAG, Session Management, Agent Stats tables

-- =====================================================
-- Part 1: Knowledge Base Tables (kb_documents, kb_chunks)
-- =====================================================

-- Knowledge Base Documents Table
CREATE TABLE IF NOT EXISTS kb_documents (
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

-- Indexes for kb_documents
CREATE INDEX IF NOT EXISTS idx_kb_documents_category ON kb_documents(category);
CREATE INDEX IF NOT EXISTS idx_kb_documents_status ON kb_documents(status);
CREATE INDEX IF NOT EXISTS idx_kb_documents_created_by ON kb_documents(created_by);
CREATE INDEX IF NOT EXISTS idx_kb_documents_created_at ON kb_documents(created_at);

-- Knowledge Base Chunks Table (for RAG vector storage)
CREATE TABLE IF NOT EXISTS kb_chunks (
    id VARCHAR(36) PRIMARY KEY,
    document_id VARCHAR(36) NOT NULL,
    chunk_order INTEGER NOT NULL,
    content TEXT NOT NULL,
    vector TEXT,
    token_count INTEGER DEFAULT 0,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (document_id) REFERENCES kb_documents(id) ON DELETE CASCADE
);

-- Indexes for kb_chunks
CREATE INDEX IF NOT EXISTS idx_kb_chunks_document_id ON kb_chunks(document_id);
CREATE INDEX IF NOT EXISTS idx_kb_chunks_created_at ON kb_chunks(created_at);

-- =====================================================
-- Part 2: Customer Service Session Tables
-- =====================================================

-- CSS Sessions Table
CREATE TABLE IF NOT EXISTS css_sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id BIGINT,
    channel VARCHAR(50) NOT NULL DEFAULT 'web',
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

-- Indexes for css_sessions
CREATE INDEX IF NOT EXISTS idx_css_sessions_status ON css_sessions(status);
CREATE INDEX IF NOT EXISTS idx_css_sessions_user_id ON css_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_css_sessions_assigned_to ON css_sessions(assigned_to);
CREATE INDEX IF NOT EXISTS idx_css_sessions_last_active ON css_sessions(last_active_at);
CREATE INDEX IF NOT EXISTS idx_css_sessions_created_at ON css_sessions(created_at);

-- CSS Messages Table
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
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES css_sessions(id) ON DELETE CASCADE
);

-- Indexes for css_messages
CREATE INDEX IF NOT EXISTS idx_css_messages_session_id ON css_messages(session_id);
CREATE INDEX IF NOT EXISTS idx_css_messages_created_at ON css_messages(created_at);
CREATE INDEX IF NOT EXISTS idx_css_messages_role ON css_messages(role);

-- CSS Transfer Records Table
CREATE TABLE IF NOT EXISTS cs_transfers (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    from_type VARCHAR(20) NOT NULL,
    from_id VARCHAR(100),
    to_type VARCHAR(20) NOT NULL,
    to_id VARCHAR(100),
    reason VARCHAR(255),
    transferred_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES css_sessions(id) ON DELETE CASCADE
);

-- Indexes for cs_transfers
CREATE INDEX IF NOT EXISTS idx_cs_transfers_session_id ON cs_transfers(session_id);
CREATE INDEX IF NOT EXISTS idx_cs_transfers_transferred_at ON cs_transfers(transferred_at);

-- CSS Feedback Table
CREATE TABLE IF NOT EXISTS css_feedback (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    message_id VARCHAR(36),
    score INTEGER CHECK (score >= 1 AND score <= 5),
    tags TEXT,
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES css_sessions(id) ON DELETE CASCADE
);

-- Indexes for css_feedback
CREATE INDEX IF NOT EXISTS idx_css_feedback_message_id ON css_feedback(message_id);
CREATE INDEX IF NOT EXISTS idx_css_feedback_session_id ON css_feedback(session_id);

-- =====================================================
-- Part 3: Agent Management Tables
-- =====================================================

-- CS Agents Table
CREATE TABLE IF NOT EXISTS cs_agents (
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
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Indexes for cs_agents
CREATE INDEX IF NOT EXISTS idx_cs_agents_status ON cs_agents(status);
CREATE INDEX IF NOT EXISTS idx_cs_agents_user_id ON cs_agents(user_id);

-- =====================================================
-- Part 4: Statistics Tables
-- =====================================================

-- Agent Daily Statistics Table
CREATE TABLE IF NOT EXISTS css_agent_stats (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL,
    date DATE NOT NULL,
    total_sessions INTEGER DEFAULT 0,
    ai_handled INTEGER DEFAULT 0,
    human_handled INTEGER DEFAULT 0,
    avg_response_time INTEGER,
    satisfaction_score DECIMAL(3, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (agent_id) REFERENCES cs_agents(id) ON DELETE CASCADE
);

-- Indexes for css_agent_stats
CREATE INDEX IF NOT EXISTS idx_css_agent_stats_agent_id ON css_agent_stats(agent_id);
CREATE INDEX IF NOT EXISTS idx_css_agent_stats_date ON css_agent_stats(date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_css_agent_stats_agent_date ON css_agent_stats(agent_id, date);

-- Session Statistics Table
CREATE TABLE IF NOT EXISTS css_session_stats (
    id BIGSERIAL PRIMARY KEY,
    date DATE NOT NULL,
    total_sessions INTEGER DEFAULT 0,
    active_sessions INTEGER DEFAULT 0,
    closed_sessions INTEGER DEFAULT 0,
    total_messages INTEGER DEFAULT 0,
    ai_handled INTEGER DEFAULT 0,
    human_handled INTEGER DEFAULT 0,
    avg_response_time INTEGER,
    avg_session_duration INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for css_session_stats
CREATE INDEX IF NOT EXISTS idx_css_session_stats_date ON css_session_stats(date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_css_session_stats_unique_date ON css_session_stats(date);

-- =====================================================
-- Part 5: Offline Message Handling
-- =====================================================

-- CSS Offline Messages Table (for messages when agents are offline)
CREATE TABLE IF NOT EXISTS css_offline_messages (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36),
    user_id BIGINT,
    content TEXT NOT NULL,
    ai_handled BOOLEAN DEFAULT FALSE,
    follow_up_by BIGINT,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (follow_up_by) REFERENCES cs_agents(id) ON DELETE SET NULL
);

-- Indexes for css_offline_messages
CREATE INDEX IF NOT EXISTS idx_css_offline_messages_status ON css_offline_messages(status);
CREATE INDEX IF NOT EXISTS idx_css_offline_messages_user_id ON css_offline_messages(user_id);
CREATE INDEX IF NOT EXISTS idx_css_offline_messages_follow_up_by ON css_offline_messages(follow_up_by);

-- =====================================================
-- PostgreSQL-specific: Enable pgvector extension (optional)
-- =====================================================

-- Note: Uncomment the following line if you have pgvector installed
-- CREATE EXTENSION IF NOT EXISTS vector;

-- Note: For PostgreSQL with pgvector, you can use vector type for chunks:
-- ALTER TABLE kb_chunks ALTER COLUMN vector TYPE VECTOR(1536);

-- =====================================================
-- Sample Data (Optional)
-- =====================================================

-- Insert sample knowledge base documents
-- INSERT INTO kb_documents (id, title, category, tags, content, status) VALUES
-- ('doc_sample_1', 'FAQ - 常见问题', 'faq', '常见问题,帮助', '这是一份常见问题解答文档...', 'indexed'),
-- ('doc_sample_2', '产品介绍', 'product', '产品,服务', '我们的产品可以帮助您...', 'indexed');
