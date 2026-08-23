package fetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

// Fetcher 封装 RSS/Atom/JSON Feed 抓取与解析逻辑。
// 内置 HTTP 客户端与超时控制，避免抓取阻塞调度协程。
type Fetcher struct {
	client  *http.Client
	parser  *gofeed.Parser
	timeout time.Duration
}

// New 构造 Fetcher，timeout 控制 HTTP 与解析总耗时上限。
func New(timeout time.Duration) *Fetcher {
	return &Fetcher{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("停止重定向：超过 10 次")
				}
				return nil
			},
		},
		parser:  gofeed.NewParser(),
		timeout: timeout,
	}
}

// Result 表示一次抓取的结果，包含源最终可达 URL 与解析后的 Feed 对象。
type Result struct {
	FinalURL string
	Feed     *gofeed.Feed
}

// Fetch 抓取并解析给定 URL 的订阅源内容。
// 若发生 HTTP 跳转，FinalURL 反映最终地址，便于上游检测源迁移。
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*Result, error) {
	if err := validateURL(rawURL); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "rss-aggregator/1.0 (+https://github.com/rss-aggregator)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/json, text/xml, */*")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP 状态码异常: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20)) // 限制 10MB，防止超大响应
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	feed, err := f.parser.ParseString(string(body))
	if err != nil {
		return nil, fmt.Errorf("解析 Feed 失败: %w", err)
	}

	return &Result{
		FinalURL: resp.Request.URL.String(),
		Feed:     feed,
	}, nil
}

// HealthCheck 仅检查 URL 可达性与状态码，不解析内容。返回最终 URL 与状态码。
// 最终 URL 反映跟随 HTTP 跳转后的真实地址，使探活结果、持久化状态与
// HTTP 响应中的 final_url 保持一致，便于上游检测源迁移。
// HEAD 请求可能被部分站点拒绝（405 Method Not Allowed / 501 Not Implemented），
// 或在传输层失败，此时回退到 GET 重试，避免误判源为不可达。
func (f *Fetcher) HealthCheck(ctx context.Context, rawURL string) (finalURL string, status int, err error) {
	if err = validateURL(rawURL); err != nil {
		return "", 0, err
	}

	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()

	if finalURL, status, err = f.healthCheckOnce(ctx, http.MethodHead, rawURL); err == nil && !headRejected(status) {
		return finalURL, status, nil
	}
	// HEAD 被拒绝（405/501）或传输失败时回退 GET
	return f.healthCheckGet(ctx, rawURL)
}

// headRejected 判断 HEAD 响应状态码是否表明服务器不支持该方法。
func headRejected(status int) bool {
	return status == http.StatusMethodNotAllowed || status == http.StatusNotImplemented
}

// healthCheckOnce 以指定方法发起一次探活，返回跟随跳转后的最终 URL 与状态码。
// 无论状态码如何，只要请求成功完成即返回；状态码语义由调用方判断。
func (f *Fetcher) healthCheckOnce(ctx context.Context, method, rawURL string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "rss-aggregator/1.0")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	// 排空并关闭响应体，确保连接可复用，避免重定向响应体残留阻塞。
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
	}()

	// resp.Request.URL 是跟随重定向后最终请求的 URL；
	// 无跳转时与 rawURL 相同。统一以此为准，避免 HEAD 与 GET 行为不一致。
	return resp.Request.URL.String(), resp.StatusCode, nil
}

func (f *Fetcher) healthCheckGet(ctx context.Context, rawURL string) (string, int, error) {
	return f.healthCheckOnce(ctx, http.MethodGet, rawURL)
}

func validateURL(rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		return fmt.Errorf("URL 不能为空")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL 非法: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("仅支持 http/https 协议")
	}
	if u.Host == "" {
		return fmt.Errorf("URL 缺少 host")
	}
	return nil
}
