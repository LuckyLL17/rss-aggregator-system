-- 文章表
CREATE TABLE IF NOT EXISTS articles (
    id                VARCHAR(36) PRIMARY KEY,
    feed_id           VARCHAR(36) NOT NULL,
    guid              VARCHAR(512),
    link              VARCHAR(2048),
    title             VARCHAR(1024),
    summary           TEXT,
    content           TEXT,
    author            VARCHAR(256),
    published_at      TIMESTAMP,
    source_updated_at TIMESTAMP,
    read              BOOLEAN DEFAULT FALSE,
    pushed            BOOLEAN DEFAULT FALSE,
    created_at        TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at        TIMESTAMP
);

-- 复合唯一索引：按订阅源 + GUID 去重
CREATE UNIQUE INDEX IF NOT EXISTS idx_articles_feed_guid ON articles(feed_id, guid);
-- 复合唯一索引：无 GUID 时按订阅源 + link 去重
CREATE UNIQUE INDEX IF NOT EXISTS idx_articles_feed_link ON articles(feed_id, link);

CREATE INDEX IF NOT EXISTS idx_articles_feed_id ON articles(feed_id);
CREATE INDEX IF NOT EXISTS idx_articles_published ON articles(published_at);
CREATE INDEX IF NOT EXISTS idx_articles_read ON articles(read);
CREATE INDEX IF NOT EXISTS idx_articles_pushed ON articles(pushed);
CREATE INDEX IF NOT EXISTS idx_articles_deleted ON articles(deleted_at);
