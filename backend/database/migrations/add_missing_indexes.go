package migrations

import (
	"github.com/clarkzhu2020/aidecms/pkg/database"
)

// AddMissingIndexes 添加缺失的索引以优化查询性能
func AddMissingIndexes(db *database.Database) error {
	// Posts 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_posts_status_created_at ON posts(status, created_at DESC)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_posts_author_category ON posts(author_id, category_id)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_posts_slug ON posts(slug)`)

	// Comments 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_comments_post_status ON comments(post_id, status)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_comments_parent ON comments(parent_id)`)

	// Categories 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_categories_parent ON categories(parent_id)`)

	// Media 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_media_user ON media(user_id)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_media_type ON media(type)`)

	// Users 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_users_status ON users(status)`)

	// CSS Sessions 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_css_sessions_status ON css_sessions(status)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_css_sessions_agent ON css_sessions(agent_id)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_css_messages_session ON css_messages(session_id)`)

	// KB Documents 表索引
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_kb_documents_status ON kb_documents(status)`)
	db.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_kb_chunks_document ON kb_chunks(document_id)`)

	return nil
}
