# 提醒 / Reminder

用 [MyGo](https://github.com/egoist/mygo) 原生 UI（纯 Go，无 WebView）写的提醒小工具：可以同时管理多条提醒，到点弹出系统通知。

## 功能

- **多条提醒**：左侧列表管理任意多条提醒，新建、切换、删除，各自独立开关
- **下次提醒**：编辑卡片里显示这条提醒的下一次触发时间（今天 / 明天 / 后天 / 日期）
- **重复方式**：仅一次、每天、工作日、每周（可选星期几）、每隔 N 分钟 / 小时（可设置开始时间，默认当前时间）
- **工作时间**：每条提醒可设置一个或多个每日时间段（可跨午夜），只在这些时段内提醒；不设置即全天
- **系统通知**：到点弹出通知并带上提醒内容，点击通知打开窗口并选中那条提醒
- **托盘常驻**：关闭窗口只是隐藏到托盘；左键点击托盘图标直接打开窗口，右键菜单可逐条开关提醒、切换主题、开机自启、退出
- **开机自启**：登录 Windows 时自动启动，并静默待在托盘
- **手动主题**：跟随系统 / 浅色 / 深色，界面与标题栏一起切换，选择会记住
- **本地时间**：日期时间按本地时区和系统区域格式显示（如 `2026年10月30日 09:00`、`UTC+08:00`）
- **响应式布局**：窗口够宽时列表与编辑器并排，变窄后两者切换显示；内容超出高度时在卡片内滚动
- **单实例**：再次启动会唤起已有窗口
- **自动保存**：设置写到 `%AppData%\Reminder\settings.json`，重启后保留

## 开发

Go 由 [mise](https://mise.jdx.dev/) 管理（见 `mise.toml` 中的 `go = "1.27.3"`）。

```sh
mise install
go tool mygo dev     # 或 mise run dev，改 .go 文件后自动重启
go test ./...        # 或 mise run test，视图测试无需窗口
mise run lint        # golangci-lint 全项目检查
go tool mygo build   # 或 mise run build，产物在 build/windows-amd64/
```

Git 提交时 [lefthook](https://lefthook.dev/) 的 pre-commit 钩子会先 `gofmt` 暂存的 `.go` 文件，再跑 `golangci-lint`；克隆后执行一次 `lefthook install` 即可启用。

打包结果：

```
build/windows-amd64/
├── Reminder.exe
└── reminder-setup-0.1.0-amd64.exe
```

应用名、标识符、图标和平台信息在 `mygo.json` 里配置；图标在 `resources/`。
