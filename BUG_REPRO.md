# 并发抓取结果顺序与数量

## Bug 是什么

手动触发全量抓取时，多个订阅源并发执行会让返回结果顺序依赖完成先后，并发追加结果还可能造成记录丢失，接口返回的数量与启用订阅源数量不一致。

## 如何触发

准备多个启用的订阅源，同时触发全量抓取，并比较返回摘要与启用订阅源列表的顺序和数量；在竞态检测下观察并发结果收集过程。

## 根因

`internal/service/fetch_service.go` 的 `FetchAll` 让多个 goroutine 并发向同一个结果切片执行 `append`，结果写入位置由完成时序决定，并且共享切片的长度和容量更新存在数据竞争。`internal/worker/fetch_worker.go` 与 `internal/handler/feed_handler.go` 将该结果继续作为手动抓取响应使用，因此并发收集层的顺序和数量问题会直接传播到接口结果。

## 运行指令

```bash
go test ./internal/verification -run ^TestFetchAllKeepsFeedOrderAndCount$ -race -count=20 -v
```

## 错误信息

并发结果收集触发数据竞争，且返回摘要首项顺序错误，目标测试失败。

## 错误堆栈

```text
=== RUN   TestFetchAllKeepsFeedOrderAndCount
==================
WARNING: DATA RACE
Read at 0x00c000010db0 by goroutine 28:
  rss-aggregator/internal/service.(*FetchService).FetchAll.func1()
      internal/service/fetch_service.go:70 +0x15c
Previous write at 0x00c000010db0 by goroutine 26:
  rss-aggregator/internal/service.(*FetchService).FetchAll.func1()
      internal/service/fetch_service.go:70 +0x1f8
--- FAIL: TestFetchAllKeepsFeedOrderAndCount (0.19s)
panic: summary[0]=feed-1 want=feed-0 [recovered, repanicked]

goroutine 37 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
panic(...)
rss-aggregator/internal/verification.TestFetchAllKeepsFeedOrderAndCount(...)
	internal/verification/task004_test.go:46 +0x98c
FAIL	rss-aggregator/internal/verification	1.085s
FAIL
```

## 验证结果

修复前目标行为稳定失败，修复后在竞态检测和 20 次重复执行下连续 5 轮通过；修复后的目标测试验证通过。
