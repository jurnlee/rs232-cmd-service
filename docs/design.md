# Windows 后台开机服务（RS232 关机信号 -> Windows 关机）设计文档

## 1. 目标与约束

### 1.1 目标
- 在 Windows 上实现一个后台服务进程，随系统开机自动启动。
- 监听指定 `COMx` 串口（RS232）输入。
- 当接收到约定“关机信号码”时，执行 Windows 关机指令。
- 可打包为可安装程序，便于部署。

### 1.2 约束
- 不使用 Visual Studio 的 C++/C# 开发环境。
- 方案需可在普通 Windows 开发机落地构建。

## 2. 技术选型

### 2.1 开发语言与工具链
- 语言：Go（原生支持 Windows，独立编译，部署简单）。
- 服务能力：`golang.org/x/sys/windows/svc`（实现 Windows Service）。
- 串口库：`go.bug.st/serial`（支持 COM 口、波特率/parity/stop bits）。
- 日志：标准输出重定向文件 + Windows Event Log（可选）。
- 构建：`go build`。
- 安装包：Inno Setup（`ISCC.exe` 编译安装脚本，无需 VS）。

### 2.2 选择理由
- Go 无需 VS 即可开发和编译。
- 生成单一 `.exe`，运维成本低。
- Inno Setup 生态成熟，可快速产出 `.exe` 安装包。

## 3. 系统架构

```text
RS232 设备
   │
   ▼
Windows COM口(COM1/COM2/...)
   │
   ▼
ShutdownService(Windows Service)
   ├─ SerialListener      // 串口读取与解码
   ├─ SignalParser        // 关机信号识别
   ├─ CommandExecutor     // 执行 shutdown 命令
   ├─ SafetyController    // 防抖、最小间隔、白名单校验
   └─ Logger              // 文件日志(可扩展 EventLog)
```

## 4. 模块设计

### 4.1 ServiceHost（服务宿主）
- 负责与 SCM（Service Control Manager）交互。
- 响应 `Start/Stop/Shutdown` 服务控制事件。
- 启动时加载配置，初始化串口监听协程。
- 停止时关闭串口句柄、刷新日志、优雅退出。

### 4.2 SerialListener（串口监听）
- 根据配置打开指定 `COMx`。
- 支持参数：
  - `baudRate`（默认 `9600`）
  - `dataBits`（默认 `8`）
  - `parity`（默认 `N`）
  - `stopBits`（默认 `1`）
  - `readTimeoutMs`（默认 `500`）
- 读取字节流后按帧边界（如 `\n`）切分并传递给解析器。
- 异常（串口断开/占用）时按退避策略重连。

### 4.3 SignalParser（信号解析）
- 输入：串口文本帧（例如 `SHUTDOWN`）。
- 支持规则：
  - 精确匹配（默认）：`SHUTDOWN`
  - 可选 CRC/校验位扩展（后续版本）。
- 输出：标准化事件 `ShutdownRequest`。

### 4.4 SafetyController（安全控制）
- 防抖：连续同类信号仅首次生效（窗口例如 5 秒）。
- 最小执行间隔：例如 60 秒内只允许一次关机动作。
- 来源校验：仅接受配置端口的信号。
- 运行开关：支持配置 `enabled=true/false`。

### 4.5 CommandExecutor（关机执行）
- 执行命令：`shutdown /s /t 0 /f`
  - `/s` 关机
  - `/t 0` 立即执行
  - `/f` 强制关闭应用
- 执行前记录审计日志。
- 命令执行失败时记录错误码并上报日志。

## 5. 配置设计

配置文件：`config.json`（安装目录下）

```json
{
  "serviceName": "RS232ShutdownService",
  "comPort": "COM3",
  "serial": {
    "baudRate": 9600,
    "dataBits": 8,
    "parity": "N",
    "stopBits": 1,
    "readTimeoutMs": 500
  },
  "shutdownSignal": "SHUTDOWN",
  "debounceMs": 5000,
  "minShutdownIntervalSec": 60,
  "logPath": "C:\\ProgramData\\RS232ShutdownService\\logs\\service.log",
  "enabled": true
}
```

## 6. 进程与权限

- 服务账户建议使用 `LocalSystem`（可执行关机）。
- 如采用低权限账户，需授予本机关机权限（`SeShutdownPrivilege`）。
- 安装目录建议：`C:\Program Files\RS232ShutdownService\`
- 可写数据目录：`C:\ProgramData\RS232ShutdownService\`

## 7. 异常与容错

- 串口不可用：写日志并间隔重试（1s -> 2s -> 4s，最大 30s）。
- 非法信号：忽略并记 debug 日志。
- 频繁触发：由最小间隔策略拦截。
- 服务崩溃恢复：设置服务恢复策略（首次/二次失败自动重启）。

## 8. 安装与打包设计

### 8.1 产物清单
- `rs232-shutdown-service.exe`（主程序）
- `config.json`（默认配置）
- `install-service.bat`（创建并启动服务）
- `uninstall-service.bat`（停止并删除服务）
- `rs232-shutdown-setup.exe`（最终安装包）

### 8.2 服务安装方式
- 推荐通过程序参数实现：
  - `rs232-shutdown-service.exe install`
  - `rs232-shutdown-service.exe uninstall`
  - `rs232-shutdown-service.exe run`（服务模式）
- 或由安装脚本执行：
  - `sc create RS232ShutdownService binPath= "...\\rs232-shutdown-service.exe run" start= auto`
  - `sc start RS232ShutdownService`

### 8.3 Inno Setup 打包
- 使用 `.iss` 脚本定义安装目录、文件复制、安装后创建服务、卸载前停止服务。
- 关键流程：
  1. 拷贝程序与配置到目标目录。
  2. 执行安装命令创建服务并设为 `auto`。
  3. 卸载时先停止并删除服务，再删除文件。

## 9. 构建与发布流程（无 VS）

1. 安装 Go（1.22+）。
2. 拉取代码并执行依赖下载。
3. 编译：
   - `go build -ldflags "-s -w" -o rs232-shutdown-service.exe ./cmd/service`
4. 安装 Inno Setup。
5. 编译安装包：
   - `ISCC.exe installer.iss`
6. 输出：`rs232-shutdown-setup.exe`

## 10. 安全与合规建议

- 协议信号建议至少包含口令或校验位，避免误触发。
- 关键动作（收到信号、执行关机、执行失败）必须审计日志留痕。
- 配置文件权限限制为管理员可写。
- 若场景要求更高安全性，可增加“二次确认码 + 时间窗”机制。

## 11. 验收标准

- 系统重启后服务自动运行。
- 正确接收 `COMx` 串口关机信号并执行关机。
- 非法信号不触发关机。
- 串口断连后恢复可自动重连。
- 安装包支持一键安装/卸载，卸载后服务不存在。

## 12. 建议目录结构

```text
project/
  src/
    cmd/service/main.go
    internal/service/host.go
    internal/serial/listener.go
    internal/parser/signal_parser.go
    internal/executor/shutdown_executor.go
    internal/safety/controller.go
    internal/config/config.go
    installer/installer.iss
  config/config.json
```
