# Agent-B 串口链路

## 负责范围
- `internal/serial`
- `internal/parser`

## 任务
- 实现 COM 口监听与读取
- 断线重连（1s->2s->4s，最大30s）
- 按换行切帧
- 解析 `SHUTDOWN` 为 `ShutdownRequest`

## 输入契约
- 串口配置来自 `config.SerialConfig`
- 输出帧到 `chan string`

## 完成标准
- 串口异常不崩溃
- 仅合法信号触发事件
- 非法/空帧忽略
