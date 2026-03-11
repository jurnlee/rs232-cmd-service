# RS232 Shutdown Service GUI 实现计划

## Context

为 RS232 Shutdown Service 添加 GUI 管理程序，方便用户进行可视化配置和服务管理。

**技术栈选择**: Wails (Go) + Vue (前端)

**MVP 功能**:
- 配置编辑器（串口参数、关机信号、防抖设置等）
- 服务控制（启动/停止/重启/安装/卸载）
- 日志查看器（实时查看运行日志）
- 系统托盘（最小化到托盘、快捷菜单）

---

## 项目结构

```
rs232-cmd-service/
├── src/                           # 现有服务代码（保持不变）
│   ├── cmd/service/main.go
│   ├── internal/
│   │   ├── config/config.go       # 复用：配置结构定义
│   │   ├── service/host.go
│   │   ├── serial/listener.go
│   │   ├── parser/signal_parser.go
│   │   ├── safety/controller.go
│   │   ├── executor/shutdown_executor.go
│   │   └── logger/logger.go
│   ├── go.mod
│   └── go.sum
├── gui/                           # 新增：GUI 应用
│   ├── main.go                    # Wails 入口
│   ├── app.go                     # 应用逻辑、前端绑定方法
│   ├── service_control.go         # Windows 服务控制
│   ├── log_reader.go              # 日志文件读取
│   ├── com_ports.go               # 串口枚举
│   ├── frontend/                  # Vue 前端
│   │   ├── src/
│   │   │   ├── App.vue            # 主布局
│   │   │   ├── components/
│   │   │   │   ├── ConfigEditor.vue    # 配置编辑器
│   │   │   │   ├── ServiceControl.vue  # 服务控制面板
│   │   │   │   ├── LogViewer.vue       # 日志查看器
│   │   │   │   └── TrayIcon.vue        # 托盘相关逻辑
│   │   │   ├── stores/
│   │   │   │   └── config.ts      # Pinia 状态管理
│   │   │   └── main.ts
│   │   ├── index.html
│   │   ├── package.json
│   │   └── vite.config.ts
│   ├── wails.json                 # Wails 配置
│   ├── go.mod
│   └── go.sum
├── config/
│   └── config.json                # 共享配置文件
├── installer/
│   └── installer.iss              # 更新：同时打包 GUI
└── README.md
```

---

## 实现步骤

### Step 1: 初始化 Wails 项目

**文件**: `gui/` 目录

1. 安装 Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
2. 初始化项目: `wails init -n rs232-gui -t vue-ts`
3. 配置 `wails.json`:
   - 设置输出目录
   - 配置构建信息

### Step 2: 后端 Go 代码实现

#### 2.1 配置管理 (`gui/app.go`)

复用 `src/internal/config` 包：

```go
// 绑定到前端的方法
func (a *App) LoadConfig() (*config.Config, error)
func (a *App) SaveConfig(cfg *config.Config) error
func (a *App) ValidateConfig(cfg *config.Config) error
```

#### 2.2 服务控制 (`gui/service_control.go`)

使用 `golang.org/x/sys/windows/svc/mgr` 管理 Windows 服务：

```go
func (a *App) GetServiceStatus() (string, error)  // 获取服务状态
func (a *App) StartService() error                 // 启动服务
func (a *App) StopService() error                   // 停止服务
func (a *App) RestartService() error                // 重启服务
func (a *App) InstallService() error                // 安装服务
func (a *App) UninstallService() error              // 卸载服务
```

#### 2.3 日志读取 (`gui/log_reader.go`)

```go
func (a *App) ReadLogs(lines int) ([]string, error)     // 读取最近 N 行日志
func (a *App) WatchLogs() // 事件流：实时推送日志（使用 Wails Events）
```

#### 2.4 串口枚举 (`gui/com_ports.go`)

使用 `go.bug.st/serial/enumerator` 枚举可用串口：

```go
func (a *App) ListComPorts() ([]string, error)  // 返回可用串口列表
```

### Step 3: 前端 Vue 实现

#### 3.1 主布局 (`App.vue`)

- 左侧导航菜单
- 右侧内容区域（根据选择显示不同组件）
- 响应式布局

#### 3.2 配置编辑器 (`ConfigEditor.vue`)

**表单字段**:
- 串口号（下拉列表，动态枚举）
- 波特率（下拉：9600, 19200, 38400, 57600, 115200）
- 数据位（下拉：5-8）
- 校验位（下拉：N/E/O）
- 停止位（下拉：1/2）
- 关机信号（文本输入，支持 HEX 格式）
- 防抖时间（数字输入，毫秒）
- 最小间隔（数字输入，秒）
- 启用开关（开关按钮）

**操作按钮**:
- 保存配置
- 重置默认值

#### 3.3 服务控制面板 (`ServiceControl.vue`)

**状态显示**:
- 服务名称
- 当前状态（运行中/已停止/未安装）
- 运行时长

**控制按钮**:
- 启动 / 停止 / 重启
- 安装 / 卸载

#### 3.4 日志查看器 (`LogViewer.vue`)

**功能**:
- 日志列表（自动滚动到最新）
- 实时更新（Wails Events）
- 日志级别过滤（INFO/WARN/ERROR）
- 关键字搜索
- 清空按钮

#### 3.5 状态管理 (`stores/config.ts`)

使用 Pinia 管理全局状态：
- 当前配置
- 服务状态
- 日志列表

### Step 4: 系统托盘集成

使用 Wails 内置托盘支持：

```go
// main.go
wails.RunAppOptions{
    Menu: app.createMenu(),
    Tray: app.createTray(),  // 系统托盘
}
```

**托盘功能**:
- 图标显示
- 右键菜单：显示窗口、启停服务、退出
- 服务状态变化时图标颜色变化

### Step 5: 构建与打包

#### 5.1 开发模式

```bash
cd gui
wails dev
```

#### 5.2 生产构建

```bash
wails build
```

产物：`gui/build/bin/rs232-gui.exe`

#### 5.3 更新安装脚本

修改 `installer/installer.iss`，同时打包：
- `rs232-shutdown-service.exe` (服务程序)
- `rs232-gui.exe` (GUI 程序)
- `config/config.json` (配置文件)

---

## 关键文件清单

| 文件路径 | 用途 |
|---------|------|
| `gui/main.go` | Wails 入口、应用配置 |
| `gui/app.go` | 前端绑定方法、核心逻辑 |
| `gui/service_control.go` | Windows 服务控制 API |
| `gui/log_reader.go` | 日志文件读取与实时推送 |
| `gui/com_ports.go` | 串口枚举 |
| `gui/frontend/src/App.vue` | 主布局 |
| `gui/frontend/src/components/ConfigEditor.vue` | 配置编辑器组件 |
| `gui/frontend/src/components/ServiceControl.vue` | 服务控制组件 |
| `gui/frontend/src/components/LogViewer.vue` | 日志查看组件 |
| `gui/wails.json` | Wails 构建配置 |

---

## 依赖项

**Go 依赖**:
- `github.com/wailsapp/wails/v2` - Wails 框架
- `golang.org/x/sys/windows/svc/mgr` - Windows 服务管理
- `go.bug.st/serial` - 串口通信（已有）
- `go.bug.st/serial/enumerator` - 串口枚举

**Node 依赖**:
- Vue 3 + TypeScript
- Pinia (状态管理)
- Element Plus 或 Naive UI (UI 组件库，可选)

---

## 验证计划

1. **配置管理测试**
   - 加载现有 `config.json`
   - 修改并保存配置
   - 验证配置是否生效（重启服务后）

2. **服务控制测试**
   - 安装/卸载服务
   - 启动/停止/重启服务
   - 状态同步更新

3. **日志查看测试**
   - 实时日志更新
   - 日志过滤功能

4. **系统托盘测试**
   - 托盘图标显示
   - 右键菜单功能
   - 最小化到托盘

---

## 注意事项

1. **管理员权限**: 服务控制需要管理员权限运行 GUI
2. **配置文件路径**: 需要正确解析相对路径和绝对路径
3. **日志文件编码**: 确保正确处理中文日志
4. **错误处理**: 所有操作需要友好的错误提示