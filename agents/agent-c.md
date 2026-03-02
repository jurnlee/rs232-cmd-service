# Agent-C 安全与执行

## 负责范围
- `internal/safety`
- `internal/executor`

## 任务
- 实现防抖、最小间隔、开关控制
- 执行关机命令：`shutdown /s /t 0 /f`
- 输出可观测错误信息

## 输入契约
- 输入事件时间戳（来自 parser）
- 输出 allow/reason

## 完成标准
- 防抖与最小间隔策略生效
- `enabled=false` 不执行关机
- 执行失败可追踪
