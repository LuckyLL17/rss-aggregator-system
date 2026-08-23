# RSS Aggregator System

RSS 订阅源聚合与邮件推送服务。基于 Go 编写的纯后端服务，定时抓取用户订阅的 RSS/Atom 源，检测新内容，并通过邮件推送给订阅者。同时附带一个轻量的 HTML 管理控制台。

## 功能特性

### 核心模块

| 模块 | 说明 |
|------|------|
| HTTP API 服务 | RESTful 接口提供订阅源管理、文章查询、推送配置 |
| 订阅源管理 | 添加 RSS/Atom 源、自动获取标题描述、分类/标签、启用/禁用、删除 |
| 文章抓取引擎 | cron 调度、并发抓取、RSS/Atom/JSON Feed 解析、新文章检测、失败重试、抓取日志 |
| 文章存储与查询 | 按 GUID/链接去重、按源/时间/已读状态查询、标记已读、全文搜索 |
| 邮件推送引擎 | 定时汇总、HTML 邮件模板、多收件人、推送频率/内容可配置、发送日志 |
| 订阅源健康检查 | 定期探活、URL 跳转检测、404/410 失效标记 |
| 用户配置 | 推送邮箱、推送时间窗口、订阅源分组 |

### 推送模式

- `digest`：标题 + 摘要（默认）
- `full`：标题 + 全文
- `titles`：仅标题列表

## 技术栈

| 层级 | 选型 |
|------|------|
| 语言 | Go 1.21+ |
| HTTP 框架 | Gin |
| 数据库 | SQLite（纯 Go 驱动 `glebarez/sqlite`，无 CGO 依赖） |
| ORM | GORM |
| RSS 解析 | github.com/mmcdole/gofeed |
| 邮件发送 | github.com/jordan-wright/email |
| 定时任务 | github.com/robfig/cron/v3 |
| 配置管理 | Viper |
| 日志 | Zap |

## 项目结构

```
rss-aggregator/
├── main.go                          # 入口：依赖装配、HTTP 启动、优雅退出
├── go.mod / go.sum
├── config/
│   ├── config.go                    # 配置结构与加载
│   └── config.yaml                  # 默认配置文件
├── internal/
│   ├── model/
│   │   ├── feed.go                  # 订阅源模型 + 健康检查/抓取日志
│   │   ├── article.go               # 文章模型 + 查询过滤参数
│   │   └── user_config.go          # 用户配置 + 推送日志
│   ├── repository/
│   │   ├── errors.go                # 共享错误定义
│   │   ├── feed_repo.go             # 订阅源数据访问
│   │   ├── article_repo.go          # 文章数据访问与去重
│   │   └── config_repo.go           # 配置与日志数据访问
│   ├── service/
│   │   ├── feed_service.go          # 订阅源业务逻辑
│   │   ├── fetch_service.go         # 抓取引擎核心（并发+重试）
│   │   ├── article_service.go       # 文章业务逻辑
│   │   ├── article_mapper.go        # gofeed.Item → model.Article 转换
│   │   ├── email_service.go         # 邮件推送与模板渲染
│   │   ├── config_service.go        # 用户配置业务
│   │   └── helpers.go               # 服务层共享工具
│   ├── handler/
│   │   ├── responses.go             # 统一 HTTP 错误响应
│   │   ├── feed_handler.go          # 订阅源接口
│   │   ├── article_handler.go       # 文章接口
│   │   └── config_handler.go        # 配置接口
│   ├── worker/
│   │   ├── fetch_worker.go          # 抓取调度任务
│   │   ├── email_worker.go          # 邮件推送调度任务
│   │   └── health_worker.go         # 健康检查调度任务
│   └── storage/
│       └── db.go                    # GORM + SQLite 初始化与迁移
├── pkg/
│   ├── fetcher/fetcher.go           # RSS 抓取与解析封装
│   ├── email/sender.go              # SMTP 邮件发送封装
│   └── logger/logger.go             # Zap 日志封装
├── api/
│   ├── router.go                    # Gin 路由注册
│   └── dto/
│       ├── feed_dto.go              # 订阅源 DTO
│       └── article_dto.go           # 文章 DTO
├── migrations/
│   ├── 001_create_feeds.sql         # 订阅源表（参考）
│   ├── 002_create_articles.sql      # 文章表（参考）
│   └── 003_create_configs.sql      # 配置与日志表（参考）
└── web/
    └── admin.html                   # HTML 管理控制台
```

> 注：服务运行时使用 GORM `AutoMigrate` 自动建表，`migrations/` 下的 SQL 仅作人工参考与备份。

## API 接口

### 健康检查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/healthz` | 服务存活探针 |
| GET | `/admin` | HTML 管理控制台 |

### 订阅源

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/feeds` | 添加订阅源（自动抓取一次填充标题） |
| GET | `/api/v1/feeds` | 订阅源列表（支持 `page`、`page_size`、`category`、`enabled` 过滤） |
| GET | `/api/v1/feeds/:id` | 订阅源详情 |
| PUT | `/api/v1/feeds/:id` | 更新订阅源 |
| DELETE | `/api/v1/feeds/:id` | 删除订阅源 |
| PATCH | `/api/v1/feeds/:id/enabled` | 启用/禁用订阅源 |
| POST | `/api/v1/feeds/fetch-now` | 手动触发抓取（可指定 `feed_id`） |
| GET | `/api/v1/feeds/:id/health` | 订阅源健康状态 |

#### 添加订阅源示例

```bash
curl -X POST http://localhost:8080/api/v1/feeds \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/rss.xml",
    "category": "tech",
    "tags": ["go", "backend"]
  }'
```

### 文章

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/articles` | 文章列表（支持 `feed_id`、`category`、`q`、`read`、`since`、`until`、分页） |
| GET | `/api/v1/articles/:id` | 文章详情 |
| PUT | `/api/v1/articles/:id/read` | 标记单篇已读 |
| PUT | `/api/v1/articles/read-all` | 全部标记已读（可指定 `feed_id`） |

#### 查询示例

```bash
# 查询某订阅源下未读文章
curl "http://localhost:8080/api/v1/articles?feed_id=xxx&read=false&page=1&page_size=20"

# 按关键词搜索
curl "http://localhost:8080/api/v1/articles?q=go语言"
```

### 配置与推送

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/config` | 获取当前配置 |
| PUT | `/api/v1/config/email` | 更新推送邮箱（`recipients` 数组） |
| PUT | `/api/v1/config/schedule` | 更新推送频率（`schedule` cron 表达式 / `digest_mode` / `time_window_hours`） |
| GET | `/api/v1/config/push-logs` | 推送日志列表 |
| POST | `/api/v1/config/push-now` | 手动触发一次推送 |

#### 配置邮箱示例

```bash
curl -X PUT http://localhost:8080/api/v1/config/email \
  -H "Content-Type: application/json" \
  -d '{"recipients": ["user1@example.com", "user2@example.com"]}'
```

#### 配置调度示例

```bash
curl -X PUT http://localhost:8080/api/v1/config/schedule \
  -H "Content-Type: application/json" \
  -d '{
    "schedule": "0 9 * * *",
    "digest_mode": "full",
    "time_window_hours": 24
  }'
```

## 后台任务

| 任务 | 默认调度 | 说明 |
|------|----------|------|
| 抓取所有订阅源 | `@every 30m` | 并发抓取所有启用源，去重入库 |
| 邮件推送 | `0 8 * * *`（每天 8 点） | 汇总时间窗口内未推送文章 |
| 健康检查 | `@every 6h` | 探活所有启用源 |

调度表达式遵循标准 cron 五段式（分 时 日 月 周），亦支持 `@every <duration>` 形式。

## 快速开始

### 1. 构建

```bash
go build -o rss-aggregator ./main.go
```

### 2. 配置

编辑 [config/config.yaml](config/config.yaml)，按需修改：

```yaml
server:
  host: "0.0.0.0"
  port: 8080

database:
  driver: "sqlite"
  dsn: "data/rss.db"

fetch:
  interval: "30m"
  timeout: "15s"
  concurrency: 5
  max_retries: 3

email:
  smtp_host: "smtp.example.com"
  smtp_port: 587
  smtp_username: ""
  smtp_password: ""
  from: "rss-aggregator@example.com"
  use_tls: true
  digest_mode: "digest"
  schedule: "0 8 * * *"

health:
  interval: "6h"

log:
  level: "info"
  encoding: "json"
  output: "data/app.log"
```

### 3. 运行

```bash
# 使用默认配置
./rss-aggregator

# 指定配置文件
./rss-aggregator --config ./config/config.yaml
```

### 4. 访问控制台

浏览器打开 `http://localhost:8080/admin`，可在 Web 界面完成：

- 添加/删除/启用/禁用订阅源
- 手动触发抓取与健康检查
- 浏览文章、标记已读
- 配置推送邮箱与调度
- 查看推送日志

## 错误响应

所有错误返回统一结构：

```json
{
  "code": 400,
  "message": "错误描述"
}
```

| HTTP 状态码 | 含义 |
|-------------|------|
| 400 | 请求参数非法 |
| 404 | 资源不存在 |
| 409 | 资源冲突（如订阅源已存在） |
| 422 | 业务校验失败（如邮箱格式错误） |
| 500 | 内部错误 |

## 数据模型

### feeds（订阅源）
存储订阅源 URL、标题、描述、分类、标签、启用状态、健康状态、最近抓取时间等。

### articles（文章）
存储文章 GUID、链接、标题、摘要、正文、作者、发布时间、已读/已推送标记。

去重策略：
- 优先按 `feed_id + guid` 复合唯一索引去重
- 无 GUID 时按 `feed_id + link` 去重

### user_configs（用户配置）
单条记录，存储推送收件人、cron 表达式、推送模式、时间窗口、最近推送时间。

### feed_healths（健康检查历史）
记录每次健康检查的状态码、最终 URL、是否成功、错误信息。

### fetch_logs（抓取日志）
记录每次抓取的成功与否、新增文章数、总文章数、耗时。

### push_logs（推送日志）
记录每次推送的收件人、主题、文章数、成功与否、错误信息。

## 设计要点

### 单一职责分层
- `model`：数据结构定义，无业务逻辑
- `repository`：数据访问，不包含业务规则
- `service`：业务逻辑编排，不感知 HTTP
- `handler`：HTTP 协议适配，调用 service
- `worker`：定时任务调度，组合 service
- `pkg`：可复用的基础设施（日志、抓取、邮件）
- `api/dto`：对外数据契约，与内部 model 解耦

### 并发与重试
- 抓取引擎使用信号量控制并发数（`fetch.concurrency`）
- 单源抓取失败按指数退避重试（`fetch.max_retries`）
- 全局抓取循环使用 10 分钟超时上下文，防止长时间阻塞

### 优雅退出
- 监听 `SIGINT` / `SIGTERM`
- 依次停止 cron、HTTP 服务、关闭数据库连接
- HTTP 服务关闭超时 30 秒

### 安全性
- 抓取响应体限制 10MB，防止超大响应耗尽内存
- HTTP 客户端限制重定向次数（最多 10 次）
- 邮箱地址服务端校验格式
- 订阅源 URL 仅允许 `http`/`https` 协议

## 依赖说明

本项目使用纯 Go SQLite 驱动（`github.com/glebarez/sqlite`），**无需 CGO**，可直接交叉编译：

```bash
GOOS=linux GOARCH=amd64 go build -o rss-aggregator ./main.go
```

## 许可证

MIT
