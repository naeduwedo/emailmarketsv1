/*
 Navicat Premium Dump SQL

 Source Server         : aidecms_sqlite
 Source Server Type    : SQLite
 Source Server Version : 3045000 (3.45.0)
 Source Schema         : main

 Target Server Type    : SQLite
 Target Server Version : 3045000 (3.45.0)
 File Encoding         : 65001

 Date: 19/03/2026 13:24:42
*/

PRAGMA foreign_keys = false;

-- ----------------------------
-- Table structure for categories
-- ----------------------------
DROP TABLE IF EXISTS "categories";
CREATE TABLE "categories" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "name" VARCHAR(100) NOT NULL,
  "slug" VARCHAR(100) NOT NULL,
  "description" TEXT,
  "parent_id" INTEGER,
  "sort" INTEGER DEFAULT 0,
  "image" VARCHAR(500),
  "meta_title" VARCHAR(200),
  "meta_description" TEXT,
  FOREIGN KEY ("parent_id") REFERENCES "categories" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("slug" ASC)
);

-- ----------------------------
-- Records of categories
-- ----------------------------

-- ----------------------------
-- Table structure for coinbase_orders
-- ----------------------------
DROP TABLE IF EXISTS "coinbase_orders";
CREATE TABLE "coinbase_orders" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "order_id" VARCHAR(100) NOT NULL,
  "client_order_id" VARCHAR(100),
  "external_id" VARCHAR(100),
  "product_id" VARCHAR(20) NOT NULL,
  "side" VARCHAR(10) NOT NULL,
  "order_type" VARCHAR(20) NOT NULL,
  "size" VARCHAR(50),
  "funds" VARCHAR(50),
  "limit_price" VARCHAR(50),
  "stop_price" VARCHAR(50),
  "filled_size" VARCHAR(50) DEFAULT '0',
  "average_fill_price" VARCHAR(50),
  "fill_fees" VARCHAR(50) DEFAULT '0',
  "status" VARCHAR(20) NOT NULL,
  "settled" BOOLEAN DEFAULT 0,
  "expired_at" DATETIME,
  "time_in_force" VARCHAR(10),
  "post_only" BOOLEAN DEFAULT 0,
  "metadata" TEXT,
  "raw_data" TEXT,
  "user_id" INTEGER,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("order_id" ASC)
);

-- ----------------------------
-- Records of coinbase_orders
-- ----------------------------

-- ----------------------------
-- Table structure for coinbase_payment_links
-- ----------------------------
DROP TABLE IF EXISTS "coinbase_payment_links";
CREATE TABLE "coinbase_payment_links" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "link_id" VARCHAR(100) NOT NULL,
  "external_id" VARCHAR(100),
  "amount" VARCHAR(50) NOT NULL,
  "currency" VARCHAR(10) NOT NULL,
  "title" VARCHAR(255),
  "description" TEXT,
  "status" VARCHAR(20),
  "payment_status" VARCHAR(20) DEFAULT 'pending',
  "payment_url" VARCHAR(500),
  "redirect_url" VARCHAR(500),
  "cancel_url" VARCHAR(500),
  "expires_at" DATETIME,
  "name" VARCHAR(255),
  "email" VARCHAR(255),
  "metadata" TEXT,
  "raw_data" TEXT,
  "user_id" INTEGER,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("link_id" ASC)
);

-- ----------------------------
-- Records of coinbase_payment_links
-- ----------------------------

-- ----------------------------
-- Table structure for coinbase_webhooks
-- ----------------------------
DROP TABLE IF EXISTS "coinbase_webhooks";
CREATE TABLE "coinbase_webhooks" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "webhook_id" VARCHAR(100),
  "event_type" VARCHAR(100),
  "summary" TEXT,
  "link_id" VARCHAR(100),
  "order_id" VARCHAR(100),
  "status" VARCHAR(20) DEFAULT 'pending',
  "raw_data" TEXT,
  "raw_headers" TEXT,
  UNIQUE ("webhook_id" ASC)
);

-- ----------------------------
-- Records of coinbase_webhooks
-- ----------------------------

-- ----------------------------
-- Table structure for comments
-- ----------------------------
DROP TABLE IF EXISTS "comments";
CREATE TABLE "comments" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "post_id" INTEGER NOT NULL,
  "user_id" INTEGER,
  "parent_id" INTEGER DEFAULT 0,
  "content" TEXT NOT NULL,
  "author_name" VARCHAR(100),
  "author_email" VARCHAR(100),
  "author_url" VARCHAR(200),
  "author_ip" VARCHAR(45),
  "user_agent" VARCHAR(500),
  "status" VARCHAR(20) DEFAULT 'pending',
  "rating" INTEGER DEFAULT 0,
  "is_anonymous" BOOLEAN DEFAULT 0,
  FOREIGN KEY ("post_id") REFERENCES "posts" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION
);

-- ----------------------------
-- Records of comments
-- ----------------------------

-- ----------------------------
-- Table structure for cs_agents
-- ----------------------------
DROP TABLE IF EXISTS "cs_agents";
CREATE TABLE "cs_agents" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "user_id" INTEGER NOT NULL,
  "nickname" VARCHAR(100),
  "avatar" VARCHAR(500),
  "status" VARCHAR(20) DEFAULT 'offline',
  "max_concurrent" INTEGER DEFAULT 5,
  "current_sessions" INTEGER DEFAULT 0,
  "stats" TEXT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("user_id" ASC)
);

-- ----------------------------
-- Records of cs_agents
-- ----------------------------

-- ----------------------------
-- Table structure for cs_transfers
-- ----------------------------
DROP TABLE IF EXISTS "cs_transfers";
CREATE TABLE "cs_transfers" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "session_id" VARCHAR(36) NOT NULL,
  "from_type" VARCHAR(20) NOT NULL,
  "from_id" VARCHAR(100),
  "to_type" VARCHAR(20) NOT NULL,
  "to_id" VARCHAR(100),
  "reason" VARCHAR(255),
  "transferred_at" DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ----------------------------
-- Records of cs_transfers
-- ----------------------------

-- ----------------------------
-- Table structure for css_feedback
-- ----------------------------
DROP TABLE IF EXISTS "css_feedback";
CREATE TABLE "css_feedback" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "session_id" VARCHAR(36) NOT NULL,
  "message_id" VARCHAR(36),
  "rating" INTEGER NOT NULL,
  "comment" TEXT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ----------------------------
-- Records of css_feedback
-- ----------------------------

-- ----------------------------
-- Table structure for css_messages
-- ----------------------------
DROP TABLE IF EXISTS "css_messages";
CREATE TABLE "css_messages" (
  "id" VARCHAR(36),
  "session_id" VARCHAR(36) NOT NULL,
  "role" VARCHAR(20) NOT NULL,
  "content" TEXT NOT NULL,
  "tokens" INTEGER DEFAULT 0,
  "duration" INTEGER,
  "confidence" REAL,
  "document_refs" TEXT,
  "metadata" TEXT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);

-- ----------------------------
-- Records of css_messages
-- ----------------------------

-- ----------------------------
-- Table structure for css_sessions
-- ----------------------------
DROP TABLE IF EXISTS "css_sessions";
CREATE TABLE "css_sessions" (
  "id" VARCHAR(36),
  "user_id" INTEGER,
  "channel" VARCHAR(50) NOT NULL,
  "channel_id" VARCHAR(100),
  "status" VARCHAR(20) DEFAULT 'active',
  "assigned_to" INTEGER,
  "confidence" REAL DEFAULT 0.8,
  "message_count" INTEGER DEFAULT 0,
  "last_active_at" DATETIME,
  "transfer_reason" VARCHAR(255),
  "metadata" TEXT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);

-- ----------------------------
-- Records of css_sessions
-- ----------------------------

-- ----------------------------
-- Table structure for kb_chunks
-- ----------------------------
DROP TABLE IF EXISTS "kb_chunks";
CREATE TABLE "kb_chunks" (
  "id" VARCHAR(36),
  "document_id" VARCHAR(36) NOT NULL,
  "chunk_order" INTEGER NOT NULL,
  "content" TEXT NOT NULL,
  "vector" TEXT,
  "token_count" INTEGER DEFAULT 0,
  "metadata" TEXT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  FOREIGN KEY ("document_id") REFERENCES "kb_documents" ("id") ON DELETE CASCADE
);

-- ----------------------------
-- Records of kb_chunks
-- ----------------------------
CREATE INDEX IF NOT EXISTS "idx_kb_chunks_document_id" ON "kb_chunks" ("document_id");
CREATE INDEX IF NOT EXISTS "idx_kb_chunks_created_at" ON "kb_chunks" ("created_at");

-- ----------------------------
-- Table structure for kb_documents
-- ----------------------------
DROP TABLE IF EXISTS "kb_documents";
CREATE TABLE "kb_documents" (
  "id" VARCHAR(36),
  "title" VARCHAR(255) NOT NULL,
  "category" VARCHAR(100),
  "tags" TEXT,
  "content" TEXT NOT NULL,
  "file_url" VARCHAR(500),
  "file_type" VARCHAR(50),
  "file_size" INTEGER,
  "chunk_count" INTEGER DEFAULT 0,
  "status" VARCHAR(20) DEFAULT 'processing',
  "version" INTEGER DEFAULT 1,
  "created_by" INTEGER,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id")
);

-- ----------------------------
-- Records of kb_documents
-- ----------------------------
CREATE INDEX IF NOT EXISTS "idx_kb_documents_category" ON "kb_documents" ("category");
CREATE INDEX IF NOT EXISTS "idx_kb_documents_status" ON "kb_documents" ("status");
CREATE INDEX IF NOT EXISTS "idx_kb_documents_created_by" ON "kb_documents" ("created_by");
CREATE INDEX IF NOT EXISTS "idx_kb_documents_created_at" ON "kb_documents" ("created_at");

-- ----------------------------
-- Table structure for kucoin_accounts
-- ----------------------------
DROP TABLE IF EXISTS "kucoin_accounts";
CREATE TABLE "kucoin_accounts" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "account_id" VARCHAR(100) NOT NULL,
  "currency" VARCHAR(20) NOT NULL,
  "type" VARCHAR(20) NOT NULL,
  "balance" REAL,
  "available" REAL,
  "holds" REAL,
  "last_synced_at" DATETIME,
  UNIQUE ("account_id" ASC)
);

-- ----------------------------
-- Records of kucoin_accounts
-- ----------------------------

-- ----------------------------
-- Table structure for kucoin_balance_snapshots
-- ----------------------------
DROP TABLE IF EXISTS "kucoin_balance_snapshots";
CREATE TABLE "kucoin_balance_snapshots" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "snapshot_id" VARCHAR(100) NOT NULL,
  "account_id" VARCHAR(100),
  "currency" VARCHAR(20) NOT NULL,
  "balance" REAL,
  "available" REAL,
  "holds" REAL,
  "snapshot_at" DATETIME NOT NULL,
  UNIQUE ("snapshot_id" ASC)
);

-- ----------------------------
-- Records of kucoin_balance_snapshots
-- ----------------------------

-- ----------------------------
-- Table structure for kucoin_orders
-- ----------------------------
DROP TABLE IF EXISTS "kucoin_orders";
CREATE TABLE "kucoin_orders" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "order_id" VARCHAR(100) NOT NULL,
  "client_order_id" VARCHAR(100),
  "symbol" VARCHAR(50) NOT NULL,
  "side" VARCHAR(10) NOT NULL,
  "type" VARCHAR(20) NOT NULL,
  "price" REAL,
  "size" REAL NOT NULL,
  "deal_size" REAL,
  "deal_funds" REAL,
  "fee" REAL,
  "fee_currency" VARCHAR(20),
  "stop_price" REAL,
  "time_in_force" VARCHAR(10),
  "status" VARCHAR(20),
  "kucoin_created_at" INTEGER,
  "kucoin_updated_at" INTEGER,
  "remark" TEXT,
  UNIQUE ("order_id" ASC)
);

-- ----------------------------
-- Records of kucoin_orders
-- ----------------------------

-- ----------------------------
-- Table structure for kucoin_trades
-- ----------------------------
DROP TABLE IF EXISTS "kucoin_trades";
CREATE TABLE "kucoin_trades" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "trade_id" VARCHAR(100) NOT NULL,
  "order_id" VARCHAR(100) NOT NULL,
  "symbol" VARCHAR(50) NOT NULL,
  "side" VARCHAR(10) NOT NULL,
  "price" REAL NOT NULL,
  "size" REAL NOT NULL,
  "fee" REAL,
  "fee_currency" VARCHAR(20),
  "counter_order_id" VARCHAR(100),
  "force_taker" BOOLEAN DEFAULT 0,
  "liquidity" VARCHAR(20),
  "kucoin_created_at" INTEGER,
  UNIQUE ("trade_id" ASC)
);

-- ----------------------------
-- Records of kucoin_trades
-- ----------------------------

-- ----------------------------
-- Table structure for media
-- ----------------------------
DROP TABLE IF EXISTS "media";
CREATE TABLE "media" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "user_id" INTEGER,
  "file_name" VARCHAR(255) NOT NULL,
  "original_name" VARCHAR(255),
  "file_path" VARCHAR(500) NOT NULL,
  "file_url" VARCHAR(500),
  "file_size" INTEGER,
  "file_type" VARCHAR(50),
  "mime_type" VARCHAR(100),
  "extension" VARCHAR(20),
  "hash" VARCHAR(64),
  "width" INTEGER,
  "height" INTEGER,
  "thumbnails" TEXT,
  "description" TEXT,
  "alt" VARCHAR(255),
  "title" VARCHAR(255),
  "status" VARCHAR(20) DEFAULT 'active',
  "uploaded_at" DATETIME,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION
);

-- ----------------------------
-- Records of media
-- ----------------------------

-- ----------------------------
-- Table structure for menus
-- ----------------------------
DROP TABLE IF EXISTS "menus";
CREATE TABLE "menus" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "name" VARCHAR(100) NOT NULL,
  "title" VARCHAR(200),
  "url" VARCHAR(500),
  "icon" VARCHAR(100),
  "target" VARCHAR(20) DEFAULT '_self',
  "position" VARCHAR(50) NOT NULL,
  "parent_id" INTEGER DEFAULT 0,
  "sort" INTEGER DEFAULT 0,
  "is_active" BOOLEAN DEFAULT 1,
  "css_class" VARCHAR(100),
  "description" VARCHAR(500)
);

-- ----------------------------
-- Records of menus
-- ----------------------------

-- ----------------------------
-- Table structure for moonpay_transactions
-- ----------------------------
DROP TABLE IF EXISTS "moonpay_transactions";
CREATE TABLE "moonpay_transactions" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "transaction_id" VARCHAR(100) NOT NULL,
  "external_id" VARCHAR(100),
  "transaction_type" VARCHAR(20),
  "base_currency_amount" REAL NOT NULL,
  "base_currency_code" VARCHAR(10) NOT NULL,
  "quote_currency_amount" REAL,
  "quote_currency_code" VARCHAR(20),
  "currency_code" VARCHAR(20) NOT NULL,
  "wallet_address" VARCHAR(255) NOT NULL,
  "status" VARCHAR(20),
  "kyc_status" VARCHAR(20) DEFAULT 'not_started',
  "payment_method_type" VARCHAR(20),
  "fee_amount" REAL,
  "extra_fee_amount" REAL,
  "network_fee_amount" REAL,
  "customer_id" VARCHAR(100),
  "customer_email" VARCHAR(255),
  "first_name" VARCHAR(100),
  "last_name" VARCHAR(100),
  "redirect_url" VARCHAR(500),
  "widget_url" VARCHAR(500),
  "metadata" TEXT,
  "raw_data" TEXT,
  "user_id" INTEGER,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("transaction_id" ASC)
);

-- ----------------------------
-- Records of moonpay_transactions
-- ----------------------------

-- ----------------------------
-- Table structure for moonpay_webhooks
-- ----------------------------
DROP TABLE IF EXISTS "moonpay_webhooks";
CREATE TABLE "moonpay_webhooks" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "webhook_id" VARCHAR(100),
  "event_type" VARCHAR(100),
  "summary" TEXT,
  "transaction_id" VARCHAR(100),
  "status" VARCHAR(20) DEFAULT 'pending',
  "raw_data" TEXT,
  "raw_headers" TEXT,
  UNIQUE ("webhook_id" ASC)
);

-- ----------------------------
-- Records of moonpay_webhooks
-- ----------------------------

-- ----------------------------
-- Table structure for payment_refunds
-- ----------------------------
DROP TABLE IF EXISTS "payment_refunds";
CREATE TABLE "payment_refunds" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "payment_id" INTEGER NOT NULL,
  "refund_id" VARCHAR(100),
  "amount" REAL NOT NULL,
  "currency" VARCHAR(10) DEFAULT 'USD',
  "status" VARCHAR(20) DEFAULT 'pending',
  "reason" TEXT,
  "note" TEXT,
  FOREIGN KEY ("payment_id") REFERENCES "payments" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("refund_id" ASC)
);

-- ----------------------------
-- Records of payment_refunds
-- ----------------------------

-- ----------------------------
-- Table structure for payment_webhooks
-- ----------------------------
DROP TABLE IF EXISTS "payment_webhooks";
CREATE TABLE "payment_webhooks" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "event_id" VARCHAR(100),
  "event_type" VARCHAR(100),
  "resource_type" VARCHAR(100),
  "summary" TEXT,
  "resource_id" VARCHAR(100),
  "status" VARCHAR(20) DEFAULT 'pending',
  "raw_data" TEXT,
  "raw_headers" TEXT,
  UNIQUE ("event_id" ASC)
);

-- ----------------------------
-- Records of payment_webhooks
-- ----------------------------

-- ----------------------------
-- Table structure for payments
-- ----------------------------
DROP TABLE IF EXISTS "payments";
CREATE TABLE "payments" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "order_id" VARCHAR(100) NOT NULL,
  "paypal_order_id" VARCHAR(100),
  "amount" REAL NOT NULL,
  "currency" VARCHAR(10) DEFAULT 'USD',
  "status" VARCHAR(20),
  "payment_status" VARCHAR(50) DEFAULT 'CREATED',
  "payer_id" VARCHAR(100),
  "payer_email" VARCHAR(255),
  "capture_id" VARCHAR(100),
  "description" TEXT,
  "reference_id" VARCHAR(100),
  "approval_url" VARCHAR(500),
  "return_url" VARCHAR(500),
  "cancel_url" VARCHAR(500),
  "metadata" TEXT,
  "user_id" INTEGER,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("order_id" ASC)
);

-- ----------------------------
-- Records of payments
-- ----------------------------

-- ----------------------------
-- Table structure for permissions
-- ----------------------------
DROP TABLE IF EXISTS "permissions";
CREATE TABLE "permissions" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "name" VARCHAR(100) NOT NULL,
  "display_name" VARCHAR(100),
  "description" TEXT,
  "resource" VARCHAR(50),
  "action" VARCHAR(20),
  "is_system" BOOLEAN DEFAULT 0,
  UNIQUE ("name" ASC)
);

-- ----------------------------
-- Records of permissions
-- ----------------------------

-- ----------------------------
-- Table structure for post_tags
-- ----------------------------
DROP TABLE IF EXISTS "post_tags";
CREATE TABLE "post_tags" (
  "post_id" INTEGER NOT NULL,
  "tag_id" INTEGER NOT NULL,
  PRIMARY KEY ("post_id", "tag_id")
);

-- ----------------------------
-- Records of post_tags
-- ----------------------------

-- ----------------------------
-- Table structure for posts
-- ----------------------------
DROP TABLE IF EXISTS "posts";
CREATE TABLE "posts" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "title" VARCHAR(200) NOT NULL,
  "slug" VARCHAR(200) NOT NULL,
  "content" LONGTEXT,
  "excerpt" TEXT,
  "featured_image" VARCHAR(500),
  "status" VARCHAR(20) DEFAULT 'draft',
  "author_id" INTEGER NOT NULL,
  "category_id" INTEGER,
  "view_count" INTEGER DEFAULT 0,
  "like_count" INTEGER DEFAULT 0,
  "comment_count" INTEGER DEFAULT 0,
  "published_at" DATETIME,
  "meta_title" VARCHAR(200),
  "meta_description" TEXT,
  "meta_keywords" VARCHAR(500),
  FOREIGN KEY ("author_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  FOREIGN KEY ("category_id") REFERENCES "categories" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("slug" ASC)
);

-- ----------------------------
-- Records of posts
-- ----------------------------

-- ----------------------------
-- Table structure for redirects
-- ----------------------------
DROP TABLE IF EXISTS "redirects";
CREATE TABLE "redirects" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "from_url" VARCHAR(500) NOT NULL,
  "to_url" VARCHAR(500),
  "status_code" INTEGER DEFAULT 301,
  "hit_count" INTEGER DEFAULT 0,
  "is_active" BOOLEAN DEFAULT 1,
  UNIQUE ("from_url" ASC)
);

-- ----------------------------
-- Records of redirects
-- ----------------------------

-- ----------------------------
-- Table structure for role_permissions
-- ----------------------------
DROP TABLE IF EXISTS "role_permissions";
CREATE TABLE "role_permissions" (
  "role_id" INTEGER NOT NULL,
  "permission_id" INTEGER NOT NULL,
  PRIMARY KEY ("role_id", "permission_id")
);

-- ----------------------------
-- Records of role_permissions
-- ----------------------------

-- ----------------------------
-- Table structure for roles
-- ----------------------------
DROP TABLE IF EXISTS "roles";
CREATE TABLE "roles" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "name" VARCHAR(50) NOT NULL,
  "display_name" VARCHAR(100),
  "description" TEXT,
  "is_system" BOOLEAN DEFAULT 0,
  UNIQUE ("name" ASC)
);

-- ----------------------------
-- Records of roles
-- ----------------------------

-- ----------------------------
-- Table structure for sqlite_sequence
-- ----------------------------
DROP TABLE IF EXISTS "sqlite_sequence";
CREATE TABLE "sqlite_sequence" (
  "name",
  "seq"
);

-- ----------------------------
-- Records of sqlite_sequence
-- ----------------------------

-- ----------------------------
-- Table structure for stripe_payments
-- ----------------------------
DROP TABLE IF EXISTS "stripe_payments";
CREATE TABLE "stripe_payments" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "order_id" VARCHAR(100) NOT NULL,
  "payment_intent_id" VARCHAR(100),
  "charge_id" VARCHAR(100),
  "amount" INTEGER NOT NULL,
  "currency" VARCHAR(10) NOT NULL DEFAULT 'usd',
  "status" VARCHAR(20),
  "payment_status" VARCHAR(50),
  "customer_id" VARCHAR(100),
  "customer_email" VARCHAR(255),
  "description" TEXT,
  "receipt_url" VARCHAR(500),
  "metadata" TEXT,
  "user_id" INTEGER,
  FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("order_id" ASC),
  UNIQUE ("payment_intent_id" ASC)
);

-- ----------------------------
-- Records of stripe_payments
-- ----------------------------

-- ----------------------------
-- Table structure for stripe_refunds
-- ----------------------------
DROP TABLE IF EXISTS "stripe_refunds";
CREATE TABLE "stripe_refunds" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "payment_id" INTEGER NOT NULL,
  "refund_id" VARCHAR(100),
  "charge_id" VARCHAR(100),
  "amount" INTEGER NOT NULL,
  "currency" VARCHAR(10) DEFAULT 'usd',
  "status" VARCHAR(20) DEFAULT 'pending',
  "reason" VARCHAR(50),
  "description" TEXT,
  FOREIGN KEY ("payment_id") REFERENCES "stripe_payments" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION,
  UNIQUE ("refund_id" ASC)
);

-- ----------------------------
-- Records of stripe_refunds
-- ----------------------------

-- ----------------------------
-- Table structure for stripe_webhooks
-- ----------------------------
DROP TABLE IF EXISTS "stripe_webhooks";
CREATE TABLE "stripe_webhooks" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "stripe_id" VARCHAR(100),
  "type" VARCHAR(100),
  "data" TEXT,
  "status" VARCHAR(20) DEFAULT 'pending',
  "error" TEXT,
  UNIQUE ("stripe_id" ASC)
);

-- ----------------------------
-- Records of stripe_webhooks
-- ----------------------------

-- ----------------------------
-- Table structure for tags
-- ----------------------------
DROP TABLE IF EXISTS "tags";
CREATE TABLE "tags" (
  "id" INTEGER PRIMARY KEY AUTOINCREMENT,
  "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "updated_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
  "deleted_at" DATETIME,
  "name" VARCHAR(50) NOT NULL,
  "slug" VARCHAR(50) NOT NULL,
  "count" INTEGER DEFAULT 0,
  UNIQUE ("name" ASC),
  UNIQUE ("slug" ASC)
);

-- ----------------------------
-- Records of tags
-- ----------------------------

-- ----------------------------
-- Table structure for user_roles
-- ----------------------------
DROP TABLE IF EXISTS "user_roles";
CREATE TABLE "user_roles" (
  "user_id" INTEGER NOT NULL,
  "role_id" INTEGER NOT NULL,
  PRIMARY KEY ("user_id", "role_id")
);

-- ----------------------------
-- Records of user_roles
-- ----------------------------

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS "users";
CREATE TABLE "users" (
  "id" integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  "created_at" datetime,
  "updated_at" datetime,
  "deleted_at" datetime,
  "name" text NOT NULL,
  "email" text,
  "password" text
);

-- ----------------------------
-- Records of users
-- ----------------------------

-- ----------------------------
-- Indexes structure for table categories
-- ----------------------------
CREATE INDEX "idx_categories_deleted_at"
ON "categories" (
  "deleted_at" ASC
);
CREATE INDEX "idx_categories_parent_id"
ON "categories" (
  "parent_id" ASC
);

-- ----------------------------
-- Indexes structure for table coinbase_orders
-- ----------------------------
CREATE INDEX "idx_coinbase_orders_client_order_id"
ON "coinbase_orders" (
  "client_order_id" ASC
);
CREATE INDEX "idx_coinbase_orders_deleted_at"
ON "coinbase_orders" (
  "deleted_at" ASC
);
CREATE INDEX "idx_coinbase_orders_external_id"
ON "coinbase_orders" (
  "external_id" ASC
);
CREATE INDEX "idx_coinbase_orders_order_id"
ON "coinbase_orders" (
  "order_id" ASC
);
CREATE INDEX "idx_coinbase_orders_product_id"
ON "coinbase_orders" (
  "product_id" ASC
);
CREATE INDEX "idx_coinbase_orders_status"
ON "coinbase_orders" (
  "status" ASC
);
CREATE INDEX "idx_coinbase_orders_user_id"
ON "coinbase_orders" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table coinbase_payment_links
-- ----------------------------
CREATE INDEX "idx_coinbase_payment_links_deleted_at"
ON "coinbase_payment_links" (
  "deleted_at" ASC
);
CREATE INDEX "idx_coinbase_payment_links_external_id"
ON "coinbase_payment_links" (
  "external_id" ASC
);
CREATE INDEX "idx_coinbase_payment_links_link_id"
ON "coinbase_payment_links" (
  "link_id" ASC
);
CREATE INDEX "idx_coinbase_payment_links_payment_status"
ON "coinbase_payment_links" (
  "payment_status" ASC
);
CREATE INDEX "idx_coinbase_payment_links_status"
ON "coinbase_payment_links" (
  "status" ASC
);
CREATE INDEX "idx_coinbase_payment_links_user_id"
ON "coinbase_payment_links" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table coinbase_webhooks
-- ----------------------------
CREATE INDEX "idx_coinbase_webhooks_deleted_at"
ON "coinbase_webhooks" (
  "deleted_at" ASC
);
CREATE INDEX "idx_coinbase_webhooks_event_type"
ON "coinbase_webhooks" (
  "event_type" ASC
);
CREATE INDEX "idx_coinbase_webhooks_link_id"
ON "coinbase_webhooks" (
  "link_id" ASC
);
CREATE INDEX "idx_coinbase_webhooks_order_id"
ON "coinbase_webhooks" (
  "order_id" ASC
);
CREATE INDEX "idx_coinbase_webhooks_status"
ON "coinbase_webhooks" (
  "status" ASC
);

-- ----------------------------
-- Indexes structure for table comments
-- ----------------------------
CREATE INDEX "idx_comments_deleted_at"
ON "comments" (
  "deleted_at" ASC
);
CREATE INDEX "idx_comments_parent_id"
ON "comments" (
  "parent_id" ASC
);
CREATE INDEX "idx_comments_post_id"
ON "comments" (
  "post_id" ASC
);
CREATE INDEX "idx_comments_status"
ON "comments" (
  "status" ASC
);
CREATE INDEX "idx_comments_user_id"
ON "comments" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table cs_agents
-- ----------------------------
CREATE INDEX "idx_cs_agents_status"
ON "cs_agents" (
  "status" ASC
);

-- ----------------------------
-- Indexes structure for table cs_transfers
-- ----------------------------
CREATE INDEX "idx_cs_transfers_session_id"
ON "cs_transfers" (
  "session_id" ASC
);
CREATE INDEX "idx_cs_transfers_transferred_at"
ON "cs_transfers" (
  "transferred_at" ASC
);

-- ----------------------------
-- Indexes structure for table css_feedback
-- ----------------------------
CREATE INDEX "idx_css_feedback_message_id"
ON "css_feedback" (
  "message_id" ASC
);
CREATE INDEX "idx_css_feedback_session_id"
ON "css_feedback" (
  "session_id" ASC
);

-- ----------------------------
-- Indexes structure for table css_messages
-- ----------------------------
CREATE INDEX "idx_css_messages_created_at"
ON "css_messages" (
  "created_at" ASC
);
CREATE INDEX "idx_css_messages_role"
ON "css_messages" (
  "role" ASC
);
CREATE INDEX "idx_css_messages_session_id"
ON "css_messages" (
  "session_id" ASC
);

-- ----------------------------
-- Indexes structure for table css_sessions
-- ----------------------------
CREATE INDEX "idx_css_sessions_assigned_to"
ON "css_sessions" (
  "assigned_to" ASC
);
CREATE INDEX "idx_css_sessions_channel"
ON "css_sessions" (
  "channel" ASC
);
CREATE INDEX "idx_css_sessions_last_active_at"
ON "css_sessions" (
  "last_active_at" ASC
);
CREATE INDEX "idx_css_sessions_status"
ON "css_sessions" (
  "status" ASC
);
CREATE INDEX "idx_css_sessions_user_id"
ON "css_sessions" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table kb_chunks
-- ----------------------------
CREATE INDEX "idx_kb_chunks_document_id"
ON "kb_chunks" (
  "document_id" ASC
);

-- ----------------------------
-- Indexes structure for table kb_documents
-- ----------------------------
CREATE INDEX "idx_kb_documents_category"
ON "kb_documents" (
  "category" ASC
);
CREATE INDEX "idx_kb_documents_created_by"
ON "kb_documents" (
  "created_by" ASC
);
CREATE INDEX "idx_kb_documents_status"
ON "kb_documents" (
  "status" ASC
);

-- ----------------------------
-- Indexes structure for table kucoin_accounts
-- ----------------------------
CREATE INDEX "idx_kucoin_accounts_account_id"
ON "kucoin_accounts" (
  "account_id" ASC
);
CREATE INDEX "idx_kucoin_accounts_currency"
ON "kucoin_accounts" (
  "currency" ASC
);
CREATE INDEX "idx_kucoin_accounts_deleted_at"
ON "kucoin_accounts" (
  "deleted_at" ASC
);
CREATE INDEX "idx_kucoin_accounts_last_synced_at"
ON "kucoin_accounts" (
  "last_synced_at" ASC
);

-- ----------------------------
-- Indexes structure for table kucoin_balance_snapshots
-- ----------------------------
CREATE INDEX "idx_kucoin_balance_snapshots_account_id"
ON "kucoin_balance_snapshots" (
  "account_id" ASC
);
CREATE INDEX "idx_kucoin_balance_snapshots_currency"
ON "kucoin_balance_snapshots" (
  "currency" ASC
);
CREATE INDEX "idx_kucoin_balance_snapshots_deleted_at"
ON "kucoin_balance_snapshots" (
  "deleted_at" ASC
);
CREATE INDEX "idx_kucoin_balance_snapshots_snapshot_at"
ON "kucoin_balance_snapshots" (
  "snapshot_at" ASC
);
CREATE INDEX "idx_kucoin_balance_snapshots_snapshot_id"
ON "kucoin_balance_snapshots" (
  "snapshot_id" ASC
);

-- ----------------------------
-- Indexes structure for table kucoin_orders
-- ----------------------------
CREATE INDEX "idx_kucoin_orders_client_order_id"
ON "kucoin_orders" (
  "client_order_id" ASC
);
CREATE INDEX "idx_kucoin_orders_deleted_at"
ON "kucoin_orders" (
  "deleted_at" ASC
);
CREATE INDEX "idx_kucoin_orders_order_id"
ON "kucoin_orders" (
  "order_id" ASC
);
CREATE INDEX "idx_kucoin_orders_status"
ON "kucoin_orders" (
  "status" ASC
);
CREATE INDEX "idx_kucoin_orders_symbol"
ON "kucoin_orders" (
  "symbol" ASC
);

-- ----------------------------
-- Indexes structure for table kucoin_trades
-- ----------------------------
CREATE INDEX "idx_kucoin_trades_deleted_at"
ON "kucoin_trades" (
  "deleted_at" ASC
);
CREATE INDEX "idx_kucoin_trades_order_id"
ON "kucoin_trades" (
  "order_id" ASC
);
CREATE INDEX "idx_kucoin_trades_symbol"
ON "kucoin_trades" (
  "symbol" ASC
);
CREATE INDEX "idx_kucoin_trades_trade_id"
ON "kucoin_trades" (
  "trade_id" ASC
);

-- ----------------------------
-- Indexes structure for table media
-- ----------------------------
CREATE INDEX "idx_media_deleted_at"
ON "media" (
  "deleted_at" ASC
);
CREATE INDEX "idx_media_hash"
ON "media" (
  "hash" ASC
);
CREATE INDEX "idx_media_user_id"
ON "media" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table menus
-- ----------------------------
CREATE INDEX "idx_menus_deleted_at"
ON "menus" (
  "deleted_at" ASC
);

-- ----------------------------
-- Indexes structure for table moonpay_transactions
-- ----------------------------
CREATE INDEX "idx_moonpay_transactions_customer_id"
ON "moonpay_transactions" (
  "customer_id" ASC
);
CREATE INDEX "idx_moonpay_transactions_deleted_at"
ON "moonpay_transactions" (
  "deleted_at" ASC
);
CREATE INDEX "idx_moonpay_transactions_external_id"
ON "moonpay_transactions" (
  "external_id" ASC
);
CREATE INDEX "idx_moonpay_transactions_status"
ON "moonpay_transactions" (
  "status" ASC
);
CREATE INDEX "idx_moonpay_transactions_transaction_id"
ON "moonpay_transactions" (
  "transaction_id" ASC
);
CREATE INDEX "idx_moonpay_transactions_user_id"
ON "moonpay_transactions" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table moonpay_webhooks
-- ----------------------------
CREATE INDEX "idx_moonpay_webhooks_deleted_at"
ON "moonpay_webhooks" (
  "deleted_at" ASC
);
CREATE INDEX "idx_moonpay_webhooks_event_type"
ON "moonpay_webhooks" (
  "event_type" ASC
);
CREATE INDEX "idx_moonpay_webhooks_status"
ON "moonpay_webhooks" (
  "status" ASC
);
CREATE INDEX "idx_moonpay_webhooks_transaction_id"
ON "moonpay_webhooks" (
  "transaction_id" ASC
);

-- ----------------------------
-- Indexes structure for table payment_refunds
-- ----------------------------
CREATE INDEX "idx_payment_refunds_deleted_at"
ON "payment_refunds" (
  "deleted_at" ASC
);
CREATE INDEX "idx_payment_refunds_payment_id"
ON "payment_refunds" (
  "payment_id" ASC
);

-- ----------------------------
-- Indexes structure for table payment_webhooks
-- ----------------------------
CREATE INDEX "idx_payment_webhooks_deleted_at"
ON "payment_webhooks" (
  "deleted_at" ASC
);
CREATE INDEX "idx_payment_webhooks_event_type"
ON "payment_webhooks" (
  "event_type" ASC
);
CREATE INDEX "idx_payment_webhooks_status"
ON "payment_webhooks" (
  "status" ASC
);

-- ----------------------------
-- Indexes structure for table payments
-- ----------------------------
CREATE INDEX "idx_payments_deleted_at"
ON "payments" (
  "deleted_at" ASC
);
CREATE INDEX "idx_payments_order_id"
ON "payments" (
  "order_id" ASC
);
CREATE INDEX "idx_payments_paypal_order_id"
ON "payments" (
  "paypal_order_id" ASC
);
CREATE INDEX "idx_payments_status"
ON "payments" (
  "status" ASC
);
CREATE INDEX "idx_payments_user_id"
ON "payments" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table permissions
-- ----------------------------
CREATE INDEX "idx_permissions_deleted_at"
ON "permissions" (
  "deleted_at" ASC
);

-- ----------------------------
-- Indexes structure for table posts
-- ----------------------------
CREATE INDEX "idx_posts_author_id"
ON "posts" (
  "author_id" ASC
);
CREATE INDEX "idx_posts_category_id"
ON "posts" (
  "category_id" ASC
);
CREATE INDEX "idx_posts_deleted_at"
ON "posts" (
  "deleted_at" ASC
);
CREATE INDEX "idx_posts_status"
ON "posts" (
  "status" ASC
);

-- ----------------------------
-- Indexes structure for table redirects
-- ----------------------------
CREATE INDEX "idx_redirects_deleted_at"
ON "redirects" (
  "deleted_at" ASC
);
CREATE INDEX "idx_redirects_from_url"
ON "redirects" (
  "from_url" ASC
);

-- ----------------------------
-- Indexes structure for table roles
-- ----------------------------
CREATE INDEX "idx_roles_deleted_at"
ON "roles" (
  "deleted_at" ASC
);

-- ----------------------------
-- Indexes structure for table stripe_payments
-- ----------------------------
CREATE INDEX "idx_stripe_payments_customer_id"
ON "stripe_payments" (
  "customer_id" ASC
);
CREATE INDEX "idx_stripe_payments_deleted_at"
ON "stripe_payments" (
  "deleted_at" ASC
);
CREATE INDEX "idx_stripe_payments_order_id"
ON "stripe_payments" (
  "order_id" ASC
);
CREATE INDEX "idx_stripe_payments_payment_intent_id"
ON "stripe_payments" (
  "payment_intent_id" ASC
);
CREATE INDEX "idx_stripe_payments_status"
ON "stripe_payments" (
  "status" ASC
);
CREATE INDEX "idx_stripe_payments_user_id"
ON "stripe_payments" (
  "user_id" ASC
);

-- ----------------------------
-- Indexes structure for table stripe_refunds
-- ----------------------------
CREATE INDEX "idx_stripe_refunds_charge_id"
ON "stripe_refunds" (
  "charge_id" ASC
);
CREATE INDEX "idx_stripe_refunds_deleted_at"
ON "stripe_refunds" (
  "deleted_at" ASC
);
CREATE INDEX "idx_stripe_refunds_payment_id"
ON "stripe_refunds" (
  "payment_id" ASC
);

-- ----------------------------
-- Indexes structure for table stripe_webhooks
-- ----------------------------
CREATE INDEX "idx_stripe_webhooks_deleted_at"
ON "stripe_webhooks" (
  "deleted_at" ASC
);
CREATE INDEX "idx_stripe_webhooks_status"
ON "stripe_webhooks" (
  "status" ASC
);
CREATE INDEX "idx_stripe_webhooks_type"
ON "stripe_webhooks" (
  "type" ASC
);

-- ----------------------------
-- Indexes structure for table tags
-- ----------------------------
CREATE INDEX "idx_tags_deleted_at"
ON "tags" (
  "deleted_at" ASC
);

-- ----------------------------
-- Indexes structure for table users
-- ----------------------------
CREATE INDEX "idx_users_deleted_at"
ON "users" (
  "deleted_at" ASC
);
CREATE UNIQUE INDEX "idx_users_email"
ON "users" (
  "email" ASC
);
CREATE INDEX "idx_users_id"
ON "users" (
  "id" ASC
);

PRAGMA foreign_keys = true;
