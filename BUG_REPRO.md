# 第005题复现说明

## Bug 是什么
取消订阅源抓取后，后台重试任务仍会等待完整退避时间，任务退出不能及时收敛。

## 如何触发
在手动抓取请求已经取消的情况下，让单次抓取失败并进入重试退避；观察任务是否立即响应取消信号并结束。

## 根因
`FeedHandler.FetchNow` 使用新的后台上下文替代请求上下文，`FetchWorker.RunOnce` 又忽略传入上下文，`FetchService.fetchOneWithRetry` 使用不可取消的 `time.Sleep`。取消信号因此无法穿过 handler、worker 和 service 的完整调用链，形成 Context 生命周期断裂。

## 运行指令
```bash
go test ./internal/verification -run ^TestFetchByIDStopsRetryAfterCancellation$ -race -count=20 -v
```

## 错误信息
目标测试稳定失败，取消后的抓取等待了重试退避时间。

## 错误堆栈
```text
=== RUN   TestFetchByIDStopsRetryAfterCancellation
--- FAIL: TestFetchByIDStopsRetryAfterCancellation (7.06s)
panic: cancelled fetch waited for retry backoff [recovered, repanicked]

goroutine 21 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
panic(...)
rss-aggregator/internal/verification.TestFetchByIDStopsRetryAfterCancellation(...)
testing.tRunner(...)
created by testing.(*T).Run
FAIL	rss-aggregator/internal/verification
FAIL
```
