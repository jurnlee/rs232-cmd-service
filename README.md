# RS232 Shutdown Service

Windows 服务程序，通过监听 RS232 串口信号触发系统关机。提供 GUI 管理工具，方便配置和服务管理。

## 项目结构

```text
rs232-shutdown-service/
├── config/                  # 配置文件
│   └── config.json          # 默认运行配置
├── dist/                    # 构建产物目录
│   ├── rs232-shutdown-service.exe  # 服务程序
│   └── rs232-gui.exe               # GUI 程序
├── docs/                    # 文档目录
├── gui/                     # GUI 应用源码
│   ├── main.go              # Wails 入口
│   ├── app.go               # 应用逻辑
│   ├── service_control.go   # 服务控制
│   ├── log_reader.go        # 日志读取
│   ├── com_ports.go         # 串口枚举
│   ├── rs232-gui.manifest   # Windows 清单文件
│   ├── rs232-gui.syso       # 嵌入资源文件
│   └── frontend/            # Vue 前端
├── installer/               # 安装程序
│   └── installer.iss        # Inno Setup 脚本
├── service/                 # 服务程序源码
│   ├── cmd/service/main.go  # 程序入口
│   └── internal/            # 内部模块
├── build.bat                # 构建脚本
├── build-installer.bat      # 打包安装程序
├── install-service.bat      # 安装服务脚本
└── uninstall-service.bat    # 卸载服务脚本
```

---

## 安装部署

提供两种部署方式：

### 方式一：完整安装（推荐）

使用 GUI 安装程序，包含服务程序和图形管理界面。

**安装步骤：**
1. 运行 `rs232-shutdown-setup.exe`（需管理员权限）
2. 按向导配置串口参数
3. 安装完成后服务自动启动，可使用 GUI 进行管理

**安装程序位置：** `installer/Output/rs232-shutdown-setup.exe`

### 方式二：仅安装服务

如果不需要图形界面，可以单独部署服务程序。

**所需文件：**
```
dist/
├── rs232-shutdown-service.exe  # 服务程序
└── config.json                  # 配置文件（需从 config/ 复制）
install-service.bat              # 安装脚本
uninstall-service.bat            # 卸载脚本
```

**安装步骤：**
1. 将上述文件复制到目标目录
2. 编辑 `config.json` 配置串口参数
3. 以管理员身份运行 `install-service.bat`

**服务管理命令：**
```powershell
sc query RS232ShutdownService    # 查看状态
sc stop RS232ShutdownService     # 停止服务
sc start RS232ShutdownService    # 启动服务
```

---

## 配置说明

编辑 `config/config.json`：

| 字段 | 说明 | 默认值 |
|------|------|--------|
| `serviceName` | Windows 服务名 | `RS232ShutdownService` |
| `comPort` | 串口号 | `COM3` |
| `serial.baudRate` | 波特率 | `9600` |
| `serial.dataBits` | 数据位 (5-8) | `8` |
| `serial.parity` | 校验位 (N/E/O) | `N` |
| `serial.stopBits` | 停止位 (1/2) | `1` |
| `serial.readTimeoutMs` | 读超时(ms) | `500` |
| `shutdownSignal` | 关机信号 | `SHUTDOWN` |
| `debounceMs` | 防抖时间(ms) | `5000` |
| `minShutdownIntervalSec` | 最小关机间隔(s) | `60` |
| `logPath` | 日志路径 | `C:\ProgramData\...\service.log` |

**关机信号格式：**
- 文本格式: `SHUTDOWN`（直接匹配）
- HEX格式: `AA BB CC 01 02`（匹配十六进制字节）

**使配置生效：**
- 通过 GUI 保存配置时，如果服务正在运行会自动重启
- 手动重启：`sc stop RS232ShutdownService && sc start RS232ShutdownService`

---

## 开发指南

### 环境准备
- Windows 10/11
- Go 1.23+
- Node.js 18+ (GUI 开发)
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### 服务程序开发

```powershell
# 调试模式
cd service
go run ./cmd/service debug --config ..\config\config.json

# 构建
go build -o ..\dist\rs232-shutdown-service.exe ./cmd/service
```

### GUI 开发

```powershell
# 开发模式（热重载）
cd gui
wails dev

# 仅构建前端（Vue）
cd gui/frontend
npm install        # 安装依赖
npm run build      # 构建生产版本
npm run dev        # 前端开发服务器

# 构建完整 GUI（嵌入前端）
cd gui
wails build
```

**前端技术栈：**
- Vue 3 + TypeScript
- Pinia 状态管理
- Vite 构建工具

**前端目录结构：**
```
gui/frontend/
├── src/
│   ├── components/     # Vue 组件
│   │   ├── ConfigEditor.vue    # 配置编辑
│   │   ├── ServiceControl.vue  # 服务控制
│   │   └── LogViewer.vue       # 日志查看
│   ├── stores/         # Pinia 状态
│   ├── App.vue         # 根组件
│   └── main.ts         # 入口
├── package.json
└── vite.config.ts
```

**Windows 资源文件 (.syso)：**

GUI 程序使用 `.syso` 文件嵌入 Windows 资源，包括：
- 应用程序图标
- UAC 权限配置（manifest）
- DPI 感知设置

```
gui/
├── rs232-gui.manifest   # Windows 清单文件（定义权限级别、兼容性）
└── rs232-gui.syso       # 编译后的资源文件（嵌入到 .exe）
```

**生成 .syso 文件：**

```powershell
# 安装 rsrc 工具（首次需要）
go install github.com/akavel/rsrc@latest

# 从 manifest 生成 .syso
cd gui
rsrc -manifest rs232-gui.manifest -o rs232-gui.syso
```

**manifest 配置说明：**
- `asInvoker`: 继承父进程权限（安装程序启动时继承管理员权限）
- `requireAdministrator`: 强制请求管理员权限（会弹出 UAC）

> 注意：修改 manifest 后需要重新生成 .syso 文件，然后重新构建 GUI。

### 完整构建

```powershell
# 构建服务程序、GUI程序，打包安装程序
.\build.bat
```

### 版本号管理

版本号统一在 `VERSION` 文件中维护，构建时自动同步到各处：

```
VERSION          # 源文件（UTF-8 格式，只含版本号）
├── build.bat    # 读取并传递给 Go 编译器和 ISCC
├── installer.iss # 使用 /DAppVersion 参数注入
└── GUI 前端      # 运行时通过 GetVersion() API 获取
```

**更新版本号：**

```powershell
# 方法1：直接编辑 VERSION 文件，然后构建

# 方法2：PowerShell 命令（注意编码）
[System.IO.File]::WriteAllText("VERSION", "1.0.4")  # 推荐，UTF-8 无 BOM

# 方法3：CMD 命令，注意 PowerShell 的 echo xxx > file 默认使用 UTF-16 编码
cmd /c "echo|set /p=1.0.4 > VERSION"

# 然后构建
.\build.bat
```

**注意事项：**
- `VERSION` 文件必须是 UTF-8 或 ASCII 编码
- PowerShell 的 `echo xxx > VERSION` 会生成 UTF-16，导致版本号为空
- 文件内容只含版本号，如 `1.0.4`（不含换行符最佳）

版本号会自动更新到：
- 构建日志：`Building RS232 Shutdown Service v1.0.4`
- 安装包文件名：`rs232-shutdown-setup-v1.0.4.exe`
- 安装程序属性（右键查看详情）
- GUI 界面标题栏：`v1.0.4`

---

## 技术栈

| 组件 | 技术 |
|------|------|
| 服务程序 | Go 1.23, go.bug.st/serial, golang.org/x/sys/windows/svc |
| GUI 应用 | Wails v2, Vue 3, TypeScript, Pinia |
| 安装程序 | Inno Setup 6 |

---

## 注意事项

1. **管理员权限**: 服务控制操作需要管理员权限
2. **配置路径**: 支持相对路径和绝对路径
3. **串口占用**: 确保目标串口未被其他程序占用
4. **日志保留**: 默认保留最近 7 天的日志文件