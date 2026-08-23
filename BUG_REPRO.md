# 第006题复现说明

## Bug 是什么
邮件投递失败后，文章状态被错误推进为已推送，后续手动推送无法再次选择这些文章。

## 如何触发
准备一批未推送文章并让邮件发送器返回拒绝错误，观察发送失败后的文章状态、推送日志和接口响应是否仍保留可重试语义。

## 根因
推送服务的发送失败路径没有把投递结果、文章状态和请求响应保持在同一条一致性边界内，失败文章会从未推送集合中消失。修复后的调用顺序应是先发送邮件，只有真实发送成功后才调用文章仓储的 `MarkPushed`；失败结果和日志则保留可重试标记。

## 运行指令
```bash
go test ./internal/verification -run ^TestPushFailureLeavesArticlesUnpushed$ -count=1 -v
```

## 错误信息
修复前邮件失败后文章被永久标记为已推送，目标测试失败；修复后同一行为验证通过。

## 错误堆栈
```text
=== RUN   TestPushFailureLeavesArticlesUnpushed
--- FAIL: TestPushFailureLeavesArticlesUnpushed (0.02s)
panic: failed email permanently marked article as pushed [recovered, repanicked]

goroutine 23 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
panic(...)
rss-aggregator/internal/verification.TestPushFailureLeavesArticlesUnpushed(...)
testing.tRunner(...)
created by testing.(*T).Run
FAIL	rss-aggregator/internal/verification
FAIL
```
