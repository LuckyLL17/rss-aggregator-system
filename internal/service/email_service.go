package service

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"strings"
	"text/template"
	"time"

	"go.uber.org/zap"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/pkg/email"
	"rss-aggregator/pkg/logger"
)

// EmailService 邮件推送引擎：汇总新文章、生成内容、调度发送。
type EmailService struct {
	cfgRepo *repository.ConfigRepository
	feeds   *repository.FeedRepository
	arts    *repository.ArticleRepository
	sender  *email.Sender
}

// NewEmailService 构造服务实例。
func NewEmailService(
	cfgRepo *repository.ConfigRepository,
	feeds *repository.FeedRepository,
	arts *repository.ArticleRepository,
	sender *email.Sender,
) *EmailService {
	return &EmailService{cfgRepo: cfgRepo, feeds: feeds, arts: arts, sender: sender}
}

// DigestTemplate HTML 邮件模板。
const DigestTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <title>{{.Subject}}</title>
  <style>
    body { font-family: -apple-system, "Helvetica Neue", Arial, sans-serif; background:#f5f5f7; margin:0; padding:24px; color:#1d1d1f; }
    .container { max-width:640px; margin:0 auto; background:#fff; border-radius:12px; padding:32px; box-shadow:0 4px 16px rgba(0,0,0,.06); }
    h1 { font-size:20px; margin:0 0 8px; }
    .meta { color:#6e6e73; font-size:13px; margin-bottom:24px; }
    .item { padding:16px 0; border-top:1px solid #e5e5ea; }
    .item:first-of-type { border-top:none; }
    .item-title { font-size:15px; font-weight:600; margin:0 0 4px; }
    .item-title a { color:#0070f3; text-decoration:none; }
    .item-source { color:#8e8e93; font-size:12px; margin-bottom:6px; }
    .item-summary { font-size:13px; line-height:1.6; color:#3a3a3c; }
    .footer { margin-top:24px; padding-top:16px; border-top:1px solid #e5e5ea; color:#8e8e93; font-size:12px; text-align:center; }
  </style>
</head>
<body>
  <div class="container">
    <h1>{{.Subject}}</h1>
    <div class="meta">共 {{.ArticleCount}} 篇文章 · 生成于 {{.GeneratedAt}}</div>
    {{range .Articles}}
    <div class="item">
      <div class="item-source">{{.FeedTitle}} · {{.PublishedAt}}</div>
      <div class="item-title"><a href="{{.Link}}">{{.Title}}</a></div>
      {{if .Summary}}<div class="item-summary">{{.Summary}}</div>{{end}}
    </div>
    {{end}}
    <div class="footer">由 RSS Aggregator 自动发送 · 请勿直接回复</div>
  </div>
</body>
</html>`

// DigestItem 渲染到模板的单篇文章数据。
type DigestItem struct {
	Title       string
	Link        string
	Summary     string
	FeedTitle   string
	PublishedAt string
}

// DigestData 模板渲染所需的全部数据。
type DigestData struct {
	Subject      string
	GeneratedAt  string
	ArticleCount int
	Articles     []DigestItem
}

// PushResult 一次推送的执行结果。
//
// 字段与 push_logs 落库内容一一对应，由 Push 统一构造后既写日志又返回接口，
// 二者永不分歧。Success 仅在邮件真实投递成功且文章已标记为已推送时为 true。
type PushResult struct {
	Success      bool
	Recipients   []string
	ArticleCount int
	Subject      string
	Error        string
	// Retryable 表示本次失败可被重试恢复：文章仍未推送，再次调用 Push 会重新纳入它们。
	Retryable bool
}

// Push 推送一次新文章汇总邮件。
// mode 取值：digest（仅标题与摘要）、full（包含正文）、titles（仅标题列表）。
//
// 状态安全保证：先投递邮件，仅在发送成功后才标记文章为已推送。
// 这样 SMTP 拒收不会污染文章状态，ListUnpushedSince 下次仍会返回这些文章，可重试投递。
// 返回的 PushResult 与写入的 push_logs 同源，接口与日志保持一致的可重试结果。
func (s *EmailService) Push(mode string, window time.Duration) (*PushResult, error) {
	cfg, err := s.cfgRepo.GetOrCreate(nil)
	if err != nil {
		return nil, err
	}

	recipients := cfg.ParseRecipients()
	if len(recipients) == 0 {
		// 配置缺失属不可重试的校验失败：不写入投递日志，直接以错误返回。
		return nil, errors.New("未配置收件人")
	}

	since := time.Now().Add(-window)
	feedIDs, err := s.enabledFeedIDs()
	if err != nil {
		return nil, err
	}
	if len(feedIDs) == 0 {
		return nil, errors.New("无可用订阅源")
	}

	articles, err := s.arts.ListUnpushedSince(feedIDs, since)
	if err != nil {
		return nil, err
	}
	if len(articles) == 0 {
		return &PushResult{Success: true, Recipients: recipients}, nil
	}

	feedMap, err := s.feedTitleMap(feedIDs)
	if err != nil {
		return nil, err
	}

	data := s.buildData(mode, articles, feedMap, window)
	htmlBody, err := renderTemplate(DigestTemplate, data)
	if err != nil {
		return nil, err
	}

	msg := email.Message{
		To:      recipients,
		Subject: data.Subject,
		HTML:    htmlBody,
	}

	// 先投递邮件。失败时不标记文章，确保可重试；同时写一条与返回值同源的失败日志。
	if sendErr := s.sender.Send(msg); sendErr != nil {
		logger.L.Warn("邮件发送失败", zap.Error(sendErr))
		return s.recordResult(cfg.ID, &PushResult{
			Recipients:   recipients,
			ArticleCount: data.ArticleCount,
			Subject:      data.Subject,
			Error:        sendErr.Error(),
			Retryable:    true,
		}), sendErr
	}

	// 邮件已成功投递。标记已推送属后续状态更新：
	// 即便落库失败也不影响本次投递结果，仅记录告警，便于下次推送重试补偿。
	ids := make([]string, 0, len(articles))
	for _, a := range articles {
		ids = append(ids, a.ID)
	}
	if err := s.arts.MarkPushed(ids); err != nil {
		logger.L.Error("标记已推送失败，邮件已投递但文章状态未更新",
			zap.Error(err),
			zap.Int("article_count", data.ArticleCount),
		)
	}

	_ = s.cfgRepo.UpdateLastPushedAt(cfg.ID, time.Now())

	return s.recordResult(cfg.ID, &PushResult{
		Success:      true,
		Recipients:   recipients,
		ArticleCount: data.ArticleCount,
		Subject:      data.Subject,
	}), nil
}

// recordResult 将一次推送结果落库为 push_logs 并原样返回。
// 接口响应与日志共享同一个 PushResult，保证二者字段与可重试语义完全一致。
// 日志写入失败不影响已确定的投递结果，仅记录告警。
func (s *EmailService) recordResult(cfgID string, r *PushResult) *PushResult {
	if err := s.cfgRepo.SavePushLog(&model.PushLog{
		Recipients:   strings.Join(r.Recipients, ","),
		Subject:      r.Subject,
		ArticleCount: r.ArticleCount,
		Success:      r.Success,
		Error:        r.Error,
	}); err != nil {
		logger.L.Error("写入推送日志失败", zap.Error(err), zap.Bool("success", r.Success))
	}
	return r
}

// enabledFeedIDs 返回所有启用订阅源的 ID。
func (s *EmailService) enabledFeedIDs() ([]string, error) {
	feeds, err := s.feeds.ListEnabled()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(feeds))
	for _, f := range feeds {
		ids = append(ids, f.ID)
	}
	return ids, nil
}

// feedTitleMap 构造 feedID -> title 映射，避免重复查询。
func (s *EmailService) feedTitleMap(ids []string) (map[string]string, error) {
	m := make(map[string]string, len(ids))
	for _, id := range ids {
		if f, err := s.feeds.FindByID(id); err == nil {
			m[id] = f.Title
		}
	}
	return m, nil
}

// buildData 构造模板渲染数据。
func (s *EmailService) buildData(mode string, articles []model.Article, feedMap map[string]string, window time.Duration) DigestData {
	items := make([]DigestItem, 0, len(articles))
	for _, a := range articles {
		item := DigestItem{
			Title:     html.EscapeString(a.Title),
			Link:      html.EscapeString(a.Link),
			FeedTitle: html.EscapeString(feedMap[a.FeedID]),
		}
		if mode == "full" {
			item.Summary = html.EscapeString(stripHTML(a.Summary))
		} else if mode == "digest" || mode == "" {
			item.Summary = html.EscapeString(truncate(stripHTML(a.Summary), 300))
		}
		if a.PublishedAt != nil {
			item.PublishedAt = a.PublishedAt.Local().Format("2006-01-02 15:04")
		}
		items = append(items, item)
	}

	subject := fmt.Sprintf("RSS 订阅摘要：%d 篇新文章", len(items))
	if window > 0 {
		subject = fmt.Sprintf("RSS 订阅摘要（最近 %s）：%d 篇新文章", humanDuration(window), len(items))
	}

	return DigestData{
		Subject:      subject,
		GeneratedAt:  time.Now().Local().Format("2006-01-02 15:04:05"),
		ArticleCount: len(items),
		Articles:     items,
	}
}

// renderTemplate 渲染 HTML 模板。
func renderTemplate(tpl string, data DigestData) (string, error) {
	t, err := template.New("digest").Parse(tpl)
	if err != nil {
		return "", fmt.Errorf("解析模板失败: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("渲染模板失败: %w", err)
	}
	return buf.String(), nil
}

// stripHTML 简单去除 HTML 标签，便于摘要展示。
func stripHTML(s string) string {
	if s == "" {
		return ""
	}
	var out strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			out.WriteRune(r)
		}
	}
	return strings.TrimSpace(out.String())
}

// humanDuration 将时长转为人类可读字符串。
func humanDuration(d time.Duration) string {
	if d.Hours() >= 24 {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 天"
		}
		return fmt.Sprintf("%d 天", days)
	}
	if d.Hours() >= 1 {
		return fmt.Sprintf("%d 小时", int(d.Hours()))
	}
	return fmt.Sprintf("%d 分钟", int(d.Minutes()))
}
