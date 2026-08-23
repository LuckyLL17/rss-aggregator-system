# 第008题复现说明

## Bug 是什么
缺少批量操作范围的请求被当成全量标记已读，调用方收到成功响应但数据范围可能被扩大。

## 如何触发
向批量标记已读接口提交异常请求体或不提供有效范围，观察接口是否在更新前拒绝请求。

## 根因
`MarkReadRequest.Validate` 将空范围视为合法，`ArticleHandler.MarkAllRead` 忽略 JSON 绑定和范围校验错误后继续调用 `ArticleService.MarkAllRead`，而 service 将空 `feed_id` 定义为全量更新。非法请求因此沿请求解析、范围校验和批量更新链路退化为全量状态污染。

## 运行指令
```bash
go test ./internal/verification -run ^TestMarkAllReadRejectsMissingScope$ -count=1 -v
```

## 错误信息
缺少范围的请求没有被拒绝，接口返回了 `204` 成功状态。

## 错误堆栈
```text
=== RUN   TestMarkAllReadRejectsMissingScope
    task008_test.go:39: status=204 body=
--- FAIL: TestMarkAllReadRejectsMissingScope (0.02s)
FAIL
FAIL	rss-aggregator/internal/verification
FAIL
```
