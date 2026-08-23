package fetcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestHealthCheck_FollowsRedirectAndReturnsFinalURL 是回归测试：
// 订阅源发生跳转后，HealthCheck 必须返回跳转后的最终地址，
// 而非原始请求 URL。否则探活结果、持久化 final_url 与 HTTP 响应不一致。
func TestHealthCheck_FollowsRedirectAndReturnsFinalURL(t *testing.T) {
	var finalCalled bool
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalCalled = true
		w.Header().Set("Content-Type", "application/rss+xml")
		w.WriteHeader(http.StatusOK)
	}))
	defer final.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 跳转到 final 站点，模拟源迁移
		http.Redirect(w, r, final.URL, http.StatusFound)
	}))
	defer origin.Close()

	f := New(5 * time.Second)
	got, status, err := f.HealthCheck(context.Background(), origin.URL)
	if err != nil {
		t.Fatalf("HealthCheck 出错: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("状态码 = %d, 期望 200", status)
	}
	if !finalCalled {
		t.Fatal("未访问到跳转目标，重定向未被跟随")
	}
	if got != final.URL {
		t.Fatalf("finalURL = %q, 期望跳转后的 %q（原始旧地址: %q）", got, final.URL, origin.URL)
	}
	if got == origin.URL {
		t.Fatalf("finalURL 等于原始旧地址 %q，跳转目标未同步", origin.URL)
	}
}

// TestHealthCheck_HEADRejectedFallsBackToGET 验证服务器以 405 拒绝 HEAD 时，
// 回退 GET 仍能返回最终地址与正常状态码，不误判为不可达。
func TestHealthCheck_HEADRejectedFallsBackToGET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	f := New(5 * time.Second)
	got, status, err := f.HealthCheck(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("HealthCheck 出错: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("状态码 = %d, 期望回退 GET 后的 200", status)
	}
	if got != srv.URL {
		t.Fatalf("finalURL = %q, 期望 %q", got, srv.URL)
	}
}

// TestHealthCheck_NoRedirect 验证无跳转时返回地址与原始 URL 一致。
func TestHealthCheck_NoRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	f := New(5 * time.Second)
	got, status, err := f.HealthCheck(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("HealthCheck 出错: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("状态码 = %d, 期望 200", status)
	}
	if got != srv.URL {
		t.Fatalf("finalURL = %q, 期望 %q", got, srv.URL)
	}
}

// TestHealthCheck_InvalidURL 验证非法 URL 直接报错。
func TestHealthCheck_InvalidURL(t *testing.T) {
	f := New(5 * time.Second)
	if _, _, err := f.HealthCheck(context.Background(), "ftp://bad"); err == nil {
		t.Fatal("期望非法协议报错，得到 nil")
	}
}

// TestFetch_FinalURLFollowsRedirect 验证完整抓取也返回跳转后的最终地址。
func TestFetch_FinalURLFollowsRedirect(t *testing.T) {
	feedBody := `<?xml version="1.0"?><rss version="2.0"><channel><title>t</title><link>http://x</link></channel></rss>`
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(feedBody))
	}))
	defer final.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, final.URL, http.StatusFound)
	}))
	defer origin.Close()

	f := New(5 * time.Second)
	res, err := f.Fetch(context.Background(), origin.URL)
	if err != nil {
		t.Fatalf("Fetch 出错: %v", err)
	}
	if !strings.HasPrefix(res.FinalURL, final.URL) {
		t.Fatalf("FinalURL = %q, 期望以跳转地址 %q 开头", res.FinalURL, final.URL)
	}
	if res.Feed == nil || res.Feed.Title != "t" {
		t.Fatalf("解析结果异常: %+v", res.Feed)
	}
}
