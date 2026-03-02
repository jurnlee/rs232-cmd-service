# RS232 关机服务任务清单（支持 AIAgent 并行开发）

注意：先创建对应的Agent

## 0. 并行开发编排

- Agent-A（服务内核）：`internal/service`、`cmd/service`
- Agent-B（串口链路）：`internal/serial`、`internal/parser`
- Agent-C（安全与执行）：`internal/safety`、`internal/executor`
- Agent-D（配置与安装）：`internal/config`、`installer`、脚本与打包
- Agent-E（集成与验收）：联调、故障注入、验收报告

并行规则：
- 每个 Agent 只改自己目录，跨目录变更走 MR/PR 合并。
- 每日集成 2 次（午/晚），由 Agent-E 统一回归。
- 接口契约先冻结后开发：事件对象、配置结构、错误码。

## 1. 任务清单

### T1 项目骨架与服务宿主（Agent-A）
- 目标：完成 Windows Service 生命周期（start/stop/shutdown）与主入口。
- 产出：
  - `cmd/service/main.go`
  - `internal/service/host.go`
  - 服务参数：`install/uninstall/run`
- 依赖：无

验收标准：
- 可执行 `install` 创建服务，启动类型为自动。
- 服务启动后可被 `sc query` 识别为 `RUNNING`。
- `stop` 后进程退出且无僵尸进程。

### T2 串口监听与重连（Agent-B）
- 目标：实现 COM 口读取、帧切分、断线重连。
- 产出：
  - `internal/serial/listener.go`
  - 串口参数支持：波特率/数据位/校验位/停止位/超时
- 依赖：T1

验收标准：
- 指定 `COMx` 可稳定读取数据。
- 串口断开后按退避重连（1s→2s→4s，最大30s）。
- 读取异常不导致服务崩溃。

### T3 信号解析（Agent-B）
- 目标：将串口帧解析为标准事件 `ShutdownRequest`。
- 产出：
  - `internal/parser/signal_parser.go`
  - 默认信号：`SHUTDOWN`（精确匹配）
- 依赖：T2

验收标准：
- 收到 `SHUTDOWN` 产生有效关机事件。
- 非法/空帧不触发事件。
- 大小写与空白处理行为与配置一致。

### T4 安全控制（Agent-C）
- 目标：实现防抖、最小间隔、开关控制。
- 产出：
  - `internal/safety/controller.go`
  - 参数：`debounceMs`、`minShutdownIntervalSec`、`enabled`
- 依赖：T3

验收标准：
- 防抖窗口内重复信号仅首次生效。
- 最小间隔内重复触发被拦截并记录日志。
- `enabled=false` 时任何信号都不执行关机。

### T5 关机执行器（Agent-C）
- 目标：执行 Windows 关机命令并返回可观测结果。
- 产出：
  - `internal/executor/shutdown_executor.go`
  - 命令：`shutdown /s /t 0 /f`
- 依赖：T4

验收标准：
- 收到允许事件后成功拉起系统关机命令。
- 命令失败可输出错误码/错误信息。
- 执行前后均有审计日志。

### T6 配置加载与校验（Agent-D）
- 目标：加载 `config.json` 并做字段校验与默认值填充。
- 产出：
  - `internal/config/config.go`
  - `config/config.json`（默认配置）
- 依赖：T1

验收标准：
- 缺省字段自动补默认值。
- 非法配置（如端口空、波特率非法）启动失败并给出明确错误。
- 运行中读取的配置与文件一致。

### T7 日志与可观测性（Agent-A）
- 目标：统一日志结构，覆盖关键路径。
- 产出：
  - 日志初始化与滚动策略（至少按文件输出）
  - 关键日志点：启动/停止、串口重连、信号命中、关机执行
- 依赖：T1、T2、T5

验收标准：
- 关键动作均可在日志检索到。
- 错误日志包含时间、模块、错误详情。
- 高并发日志下无明显阻塞或丢失。

### T8 安装与卸载脚本（Agent-D）
- 目标：完成服务安装/卸载脚本与目录权限落地。
- 产出：
  - `install-service.bat`
  - `uninstall-service.bat`
- 依赖：T1、T6

验收标准：
- 安装脚本可创建服务并启动。
- 卸载脚本可停止并删除服务。
- `Program Files` 与 `ProgramData` 目录结构正确。

### T9 安装包（Inno Setup）（Agent-D）
- 目标：生成可分发安装包 `rs232-shutdown-setup.exe`。
- 产出：
  - `installer/installer.iss`
  - 打包产物
- 依赖：T8

验收标准：
- 安装包可在干净 Windows 主机完成安装。
- 安装后服务自动启动且开机自启。
- 卸载后服务与文件清理完整。

### T10 集成联调与故障注入（Agent-E）
- 目标：完成端到端联调与失败场景验证。
- 产出：
  - 联调记录
  - 验收报告（通过/失败项）
- 依赖：T1~T9

验收标准：
- E2E：RS232 发 `SHUTDOWN` -> 服务识别 -> 触发关机链路成功。
- 异常场景：串口断开、非法信号、频繁触发、权限不足均可观测且可恢复/可定位。
- 所有 P0/P1 缺陷关闭后才允许发布。

## 2. 并行里程碑

- M1（D1-D2）：T1、T2、T6 并行完成，冻结接口契约。
- M2（D3-D4）：T3、T4、T5、T7 并行完成，完成首次集成。
- M3（D5）：T8、T9 完成，产出安装包候选版。
- M4（D6）：T10 验收通过，发布正式版。

## 3. 总体验收门禁（Release Gate）

- 功能门禁：
  - 开机自启动生效。
  - 正确信号触发关机，错误信号不触发。
- 稳定性门禁：
  - 串口异常不崩溃，可自动重连。
  - 连续运行 24h 无服务退出。
- 交付门禁：
  - 提供可安装包、默认配置、安装卸载脚本。
  - 验收报告完整，P0/P1 缺陷为 0。
