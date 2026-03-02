# RS232 Shutdown Service

## 项目结构

```text
rs232-shutdown-service/
  src/                                   # Go源码根目录
    go.mod                               # 模块定义与依赖声明
    go.sum                               # 依赖校验锁定
    cmd/
      service/
        main.go                          # 程序入口与命令分发
    internal/
      config/
        config.go                        # 配置加载/默认值/校验
      service/
        host.go                          # Windows服务生命周期与主流程
      serial/
        listener.go                      # 串口监听/读取/重连
      parser/
        signal_parser.go                 # 关机信号解析（支持HEX）
      safety/
        controller.go                    # 防抖与最小间隔控制
      executor/
        shutdown_executor.go             # Windows关机命令执行
      logger/
        logger.go                        # 日志模块（按天滚动，保留7天）
  config/
    config.json                          # 默认运行配置模板
  dist/                                  # 预留发布目录
  installer/
    installer.iss                        # Inno Setup安装脚本（含向导）
  install-service.bat                    # 创建并启动服务
  uninstall-service.bat                  # 停止并删除服务
```

## 开发与调试

### 1) 环境准备
- Windows 10/11
- Go 1.22+
- 串口设备或串口模拟工具（用于发送相应指令码）

### 2) 配置文件
编辑 `config/config.json`：
- `comPort`：目标串口，如 `COM3`
- `shutdownSignal`：触发信号，默认 `SHUTDOWN`
- `serial`：波特率、数据位、校验位、停止位、超时
- `debounceMs`、`minShutdownIntervalSec`：防抖和最小触发间隔
- `enabled`：是否启用关机动作

### 3) 本地调试运行
在项目根目录执行：

```powershell
cd src
go run ./cmd/service debug --config ..\config\config.json
```

说明：
- `debug` 为控制台模式，便于本地观察日志。
- 收到串口帧且命中 `shutdownSignal` 时会执行关机命令。

### 4) 服务模式命令
在项目根目录执行：

```powershell
cd src
go run ./cmd/service install --config ..\config\config.json
go run ./cmd/service run --config ..\config\config.json
go run ./cmd/service uninstall --config ..\config\config.json
```

## 构建步骤

在项目根目录执行：

```powershell
cd src
go mod tidy
go build -o ..\rs232-shutdown-service.exe ./cmd/service
```

产物：
- `rs232-shutdown-service.exe`（位于项目根目录）


## 打包步骤（Inno Setup）

### 1) 安装 Inno Setup
- 安装后确保 `ISCC.exe` 可用。

### 2) 先构建服务程序

```powershell
cd src
go build -o ..\rs232-shutdown-service.exe ./cmd/service
```

### 3) 生成安装包
回到项目根目录执行：

```powershell
ISCC .\installer\installer.iss
```

输出：
- `rs232-shutdown-setup.exe`


## 安装与卸载（脚本方式）

在项目根目录执行：

```powershell
.\install-service.bat
.\uninstall-service.bat
```

## 用户安装配置使用说明

### 1) 安装到目标电脑
1. 拷贝 `rs232-shutdown-setup.exe` 到目标电脑并以管理员身份运行安装。
2. 安装完成后确认服务已创建：`RS232ShutdownService`。

### 2) 配置串口与信号
编辑安装目录下配置文件：
- `<安装目录>\config\config.json`

字段含义：
- `serviceName`：Windows 服务名，默认 `RS232ShutdownService`
- `comPort`：串口号，例如 `COM3`
- `serial.baudRate`：波特率，例如 `9600`
- `serial.dataBits`：数据位，取值 `5~8`，常用 `8`
- `serial.parity`：校验位，取值 `N`(无校验) / `E`(偶校验) / `O`(奇校验)
- `serial.stopBits`：停止位，取值 `1` 或 `2`
- `serial.readTimeoutMs`：串口读超时（毫秒），例如 `500`
- `shutdownSignal`：触发关机的文本信号，需与外部发送内容完全一致
- `debounceMs`：防抖时间窗（毫秒），窗口内重复信号只处理一次
- `minShutdownIntervalSec`：最小关机触发间隔（秒），防止短时间重复关机
- `logPath`：日志文件路径
- `enabled`：是否启用关机动作，`true` 启用，`false` 禁用

重点字段：
- `comPort`：目标电脑实际串口号（如 `COM3`、`COM4`）
- `serial.baudRate` / `dataBits` / `parity` / `stopBits`：与输入信号指令码保持一致
- `shutdownSignal`：外部发送的关机信号文本（默认 `SHUTDOWN`）
- `enabled`：`true` 启用，`false` 禁用关机动作

### 3) 使配置生效
配置修改后重启服务：

```powershell
sc stop RS232ShutdownService
sc start RS232ShutdownService
```

### 4) 使用与验证
1. 外部设备通过 RS232 向配置的 `comPort` 发送 `shutdownSignal`。
2. 服务命中规则后执行 Windows 关机指令。
3. 通过日志检查执行情况（`logPath` 对应路径）。

### 5) 常见问题
- 服务启动失败：检查配置 JSON 格式与串口参数是否合法。
- 没有触发关机：确认 `comPort` 正确、串口参数匹配、`shutdownSignal` 完全一致。
- 想临时禁用：将 `enabled` 改为 `false` 并重启服务。
