# Agent-A 服务内核

## 负责范围
- `cmd/service`
- `internal/service`

## 任务
- 完成 Windows Service 生命周期：start/stop/shutdown
- 支持命令：`install`、`uninstall`、`run`、`debug`
- 打通主流程编排（调用 serial/parser/safety/executor）
- 接入统一日志

## 输入契约
- 使用 `internal/config.Config`
- 消费 `parser.Event`

## 完成标准
- 可构建 `rs232-shutdown-service.exe`
- `run` 可在服务/控制台模式运行
- 服务创建后 `start=auto`
