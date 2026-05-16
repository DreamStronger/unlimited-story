package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Database 数据库访问层
type Database struct {
	conn *sql.DB
}

// NewDatabase 创建数据库实例
func NewDatabase(dbPath string) (*Database, error) {
	// 确保数据库目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// 使用 modernc.org/sqlite 驱动（纯 Go 实现，无需 CGO）
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 启用 WAL 模式（提高并发性能）
	conn.Exec("PRAGMA journal_mode=WAL")
	conn.Exec("PRAGMA synchronous=NORMAL")
	conn.Exec("PRAGMA cache_size=10000")
	conn.Exec("PRAGMA temp_store=MEMORY")

	db := &Database{conn: conn}

	// 初始化表结构
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

// initSchema 初始化数据库表结构
func (db *Database) initSchema() error {
	schema := `
	-- 结构体定义表
	CREATE TABLE IF NOT EXISTS struct_defs (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		kind        TEXT NOT NULL CHECK(kind IN ('struct', 'union', 'anonymous_struct', 'anonymous_union')),
		size        INTEGER NOT NULL,
		alignment   INTEGER NOT NULL,
		source      TEXT NOT NULL,
		fields      TEXT NOT NULL,
		is_forward  INTEGER NOT NULL DEFAULT 0,
		created_at  INTEGER NOT NULL,
		updated_at  INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_struct_name ON struct_defs(name);
	CREATE INDEX IF NOT EXISTS idx_struct_created ON struct_defs(created_at);

	-- 自定义类型表
	CREATE TABLE IF NOT EXISTS custom_types (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL UNIQUE,
		byte_size   INTEGER NOT NULL,
		category    TEXT NOT NULL DEFAULT 'binary' CHECK(category IN ('integer', 'float', 'binary')),
		signed      INTEGER NOT NULL DEFAULT 0,
		created_at  INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_custom_type_name ON custom_types(name);

	-- typedef 定义表
	CREATE TABLE IF NOT EXISTS typedefs (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL UNIQUE,
		target_type TEXT NOT NULL,
		created_at  INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_typedef_name ON typedefs(name);

	-- 解析记录表（无外键约束）
	CREATE TABLE IF NOT EXISTS parse_records (
		id             TEXT PRIMARY KEY,
		struct_id      TEXT NOT NULL,
		struct_name    TEXT NOT NULL,
		hex_input      TEXT NOT NULL,
		stream_offset  INTEGER NOT NULL DEFAULT 0,
		byte_order     TEXT NOT NULL CHECK(byte_order IN ('big', 'little')),
		alignment      INTEGER NOT NULL,
		result         TEXT NOT NULL,
		created_at     INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_record_struct ON parse_records(struct_id);
	CREATE INDEX IF NOT EXISTS idx_record_created ON parse_records(created_at);

	-- 配置表
	CREATE TABLE IF NOT EXISTS config (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	-- 初始化默认配置
	INSERT OR IGNORE INTO config (key, value) VALUES 
		('default_byte_order', 'big'),
		('default_alignment', 'auto'),
		('theme', 'light');
	`

	_, err := db.conn.Exec(schema)
	return err
}

// Close 关闭数据库连接
func (db *Database) Close() error {
	return db.conn.Close()
}

// GetConn 获取数据库连接（用于 repository）
func (db *Database) GetConn() *sql.DB {
	return db.conn
}