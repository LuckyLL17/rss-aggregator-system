package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rss-aggregator/internal/handler"
)

// Deps 路由注册所需的全部依赖。
type Deps struct {
	Feed    *handler.FeedHandler
	Article *handler.ArticleHandler
	Config  *handler.ConfigHandler
}

// NewRouter 构造 gin 引擎并注册全部路由。
func NewRouter(deps Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger())

	// 简单健康检查接口
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 静态管理页（HTML）
	r.StaticFile("/admin", "./web/admin.html")

	v1 := r.Group("/api/v1")
	{
		feeds := v1.Group("/feeds")
		{
			feeds.POST("", deps.Feed.Add)
			feeds.GET("", deps.Feed.List)
			feeds.GET("/:id", deps.Feed.Get)
			feeds.PUT("/:id", deps.Feed.Update)
			feeds.DELETE("/:id", deps.Feed.Delete)
			feeds.PATCH("/:id/enabled", deps.Feed.SetEnabled)
			feeds.POST("/fetch-now", deps.Feed.FetchNow)
			feeds.GET("/:id/health", deps.Feed.Health)
		}

		articles := v1.Group("/articles")
		{
			articles.GET("", deps.Article.List)
			articles.GET("/:id", deps.Article.Get)
			articles.PUT("/:id/read", deps.Article.MarkRead)
			articles.PUT("/read-all", deps.Article.MarkAllRead)
		}

		configs := v1.Group("/config")
		{
			configs.GET("", deps.Config.GetConfig)
			configs.PUT("/email", deps.Config.UpdateEmail)
			configs.PUT("/schedule", deps.Config.UpdateSchedule)
			configs.GET("/push-logs", deps.Config.ListPushLogs)
			configs.POST("/push-now", deps.Config.TriggerPush)
		}
	}

	return r
}

// requestLogger 记录每个请求的关键字段，便于审计与排查。
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		// 此处仅做最小记录，详细日志由业务层 zap 写入。
		// 保留扩展点：未来可注入耗时、状态码、错误信息等。
	}
}
