-- 订阅源表
-- 注意：当前服务使用 GORM AutoMigrate，本文件作为人工参考与备份。
CREATE TABLE IF NOT EXISTS feeds (
    id           VARCHAR(36) PRIMARY KEY,
    url          VARCHAR(1024) NOT NULL,
    final_url    VARCHAR(1024),
    title        VARCHAR(512),
    description  TEXT,
    site_url     VARCHAR(1024),
    category     VARCHAR(128),
    tags         VARCHAR(512),
    enabled      BOOLEAN DEFAULT TRUE,
    healthy      BOOLEAN DEFAULT TRUE,
    last_error   TEXT,
    fetched_at   TIMESTAMP,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_feeds_url ON feeds(url);
CREATE INDEX IF NOT EXISTS idx_feeds_enabled ON feeds(enabled);
CREATE INDEX IF NOT EXISTS idx_feeds_category ON feeds(category);
CREATE INDEX IF NOT EXISTS idx_feeds_deleted ON feeds(deleted_at);
