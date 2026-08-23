-- 用户配置与日志表
CREATE TABLE IF NOT EXISTS user_configs (
    id              VARCHAR(36) PRIMARY KEY,
    recipients      TEXT,
    schedule        VARCHAR(64),
    digest_mode     VARCHAR(32),
    time_window_hours INTEGER DEFAULT 24,
    last_pushed_at  TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMP
);

-- 订阅源健康检查历史
CREATE TABLE IF NOT EXISTS feed_healths (
    id           VARCHAR(36) PRIMARY KEY,
    feed_id      VARCHAR(36) NOT NULL,
    status       INTEGER,
    final_url    VARCHAR(1024),
    success      BOOLEAN,
    message      TEXT,
    checked_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_feed_health_feed ON feed_healths(feed_id);
CREATE INDEX IF NOT EXISTS idx_feed_health_checked ON feed_healths(checked_at);

-- 抓取日志
CREATE TABLE IF NOT EXISTS fetch_logs (
    id           VARCHAR(36) PRIMARY KEY,
    feed_id      VARCHAR(36) NOT NULL,
    success      BOOLEAN,
    new_count    INTEGER DEFAULT 0,
    total_count  INTEGER DEFAULT 0,
    duration_ms  BIGINT,
    error        TEXT,
    started_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_fetch_logs_feed ON fetch_logs(feed_id);

-- 推送日志
CREATE TABLE IF NOT EXISTS push_logs (
    id            VARCHAR(36) PRIMARY KEY,
    recipients    TEXT,
    subject       VARCHAR(256),
    article_count INTEGER DEFAULT 0,
    success       BOOLEAN,
    error         TEXT,
    pushed_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_push_logs_pushed ON push_logs(pushed_at);
