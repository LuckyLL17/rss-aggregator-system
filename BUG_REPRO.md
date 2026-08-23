# 健康检查重定向地址同步

## Bug 是什么

订阅源发生 HTTP 跳转后，健康检查的最终地址、数据库中的 `final_url` 和 HTTP 响应可能仍指向旧地址，管理页面无法判断订阅源是否迁移。

## 如何触发

让订阅源的旧地址跳转到新地址，再执行健康检查并同时读取健康检查响应和订阅源记录，比较两处返回的最终地址。

## 根因

`pkg/fetcher/fetcher.go` 的 HEAD 探活路径返回原始请求地址，没有使用跟随重定向后的请求 URL；`internal/service/feed_service.go` 因此可能计算出错误的迁移状态并写入旧地址；`internal/repository/feed_repo.go` 持久化的最终地址也随之与实际探活结果不一致。抓取器、服务层和仓储层没有围绕同一个最终地址完成跨层数据流同步。

## 运行指令

```bash
go test ./internal/verification -run ^TestHealthCheckReturnsAndStoresRedirectTarget$ -count=1 -v
```

## 错误信息

健康检查响应和持久化记录没有同步到重定向后的最终地址，目标测试失败。

## 错误堆栈

```text
=== RUN   TestHealthCheckReturnsAndStoresRedirectTarget
--- FAIL: TestHealthCheckReturnsAndStoresRedirectTarget (0.01s)
panic: redirect target was not synchronized [recovered, repanicked]

goroutine 65 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
panic(...)
rss-aggregator/internal/verification.TestHealthCheckReturnsAndStoresRedirectTarget(...)
	internal/verification/task002_test.go:64 +0x7bc
FAIL	rss-aggregator/internal/verification	0.896s
FAIL
```

## 验证结果

修复前目标行为稳定失败，修复后连续 5 轮验证通过；修复后的目标测试验证通过。
