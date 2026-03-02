# Agent-D 配置与安装

## 负责范围
- `internal/config`
- `config`
- `installer`
- `*.bat`

## 任务
- 配置加载、默认值、校验
- 维护默认 `config/config.json`
- 安装/卸载脚本
- Inno Setup 打包脚本

## 完成标准
- 非法配置可阻止启动并提示
- 安装可创建并启动服务
- 卸载可停止并删除服务
