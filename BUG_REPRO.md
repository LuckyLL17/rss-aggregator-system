# 第007题复现说明

## Bug 是什么
只更新邮件推送模式或时间窗口时，后台任务可能继续使用旧的执行参数。

## 如何触发
保持计划时间不变，仅提交新的推送模式或时间窗口；随后观察接口保存结果与后台邮件任务实际参数是否一致。

## 根因
`ConfigHandler.UpdateSchedule` 只在计划表达式变化时触发 `EmailWorker.ReloadFromConfig`，模式和时间窗口变化会跳过重载。`ConfigService.UpdateSchedule` 在赋值计划表达式后又进入相同计划分支，重置模式和窗口；因此配置持久化、重载触发和邮件任务闭包捕获的参数之间形成跨层数据流不一致。

## 运行指令
```bash
go test ./internal/verification -run ^TestScheduleModeChangeReloadsWorker$ -count=1 -v
```

## 错误信息
模式或时间窗口更新没有重新加载调度器，目标行为验证失败。

## 错误堆栈
```text
=== RUN   TestScheduleModeChangeReloadsWorker
--- FAIL: TestScheduleModeChangeReloadsWorker (0.01s)
panic: mode/window update did not reload scheduler [recovered, repanicked]

goroutine 65 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
panic(...)
rss-aggregator/internal/verification.TestScheduleModeChangeReloadsWorker(...)
testing.tRunner(...)
created by testing.(*T).Run
FAIL	rss-aggregator/internal/verification
FAIL
```
