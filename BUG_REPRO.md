# 调度替换失败后的配置回滚

## Bug 是什么
提交新的邮件计划后，如果调度器拒绝替换任务，接口仍返回成功，数据库中的新配置也会覆盖旧配置，导致旧任务与持久化配置不一致。

## 如何触发
先保存一份有效的邮件计划，再让调度器在新计划替换阶段返回错误，观察接口响应以及随后读取到的计划、推送模式和时间窗口。

## 根因
1. `internal/handler/config_handler.go` 的 `ConfigHandler.UpdateSchedule` 忽略 `ScheduleReloader.ReloadFromConfig` 的失败结果，仍返回成功响应，未触发回滚。
2. `internal/service/config_service.go` 的 `ConfigService.RestoreSchedule` 没有把旧配置写回仓储，配置更新失败后无法恢复原状态。
3. `internal/worker/email_worker.go` 的 `EmailWorker.ReloadFromConfig` 先移除旧任务再注册新任务，注册失败时会留下没有有效调度任务的空窗。
4. 三层调用链共同造成配置持久化、任务替换和失败响应之间的状态污染；修复后先恢复配置并重建旧任务，再向接口报告失败，任务替换则先注册新任务后移除旧任务。

## 运行指令
```bash
go test ./internal/verification -run ^TestScheduleReloadFailureRollsBackConfig$ -count=1 -v
```

## 错误信息
修复前接口在调度器拒绝新计划后仍返回成功，随后读取到的配置没有恢复为原计划。

## 错误堆栈
```text
=== RUN   TestScheduleReloadFailureRollsBackConfig
--- FAIL: TestScheduleReloadFailureRollsBackConfig (0.01s)
panic: schedule update reported success after reload failure [recovered, repanicked]

goroutine 20 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1(...)
rss-aggregator/internal/verification.TestScheduleReloadFailureRollsBackConfig(...)
created by testing.(*T).Run
FAIL	rss-aggregator/internal/verification
FAIL
```
