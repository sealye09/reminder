# AGENTS.md

面向编码代理的项目说明；面向人的介绍见 [README.md](README.md)。

## 项目

Windows 原生提醒小工具，用 [MyGo](https://github.com/egoist/mygo)（纯 Go 原生 UI，无 WebView）编写，Go 1.27 由 [mise](https://mise.jdx.dev/) 管理（先 `mise install`）。

## 常用命令

| 命令             | 作用                                |
| ---------------- | ----------------------------------- |
| `mise run dev`   | 开发热重载，改 `.go` 文件后自动重启 |
| `mise run test`  | 全部测试，视图测试无需窗口          |
| `mise run lint`  | golangci-lint 全项目检查            |
| `mise run fmt`   | gofmt 格式化                        |
| `mise run build` | 打包到 `build/windows-amd64/`       |

## 结构

- main 包是壳层：[main.go](main.go) 入口与生命周期，[app.go](app.go) 应用状态与动作，[schedule.go](schedule.go) 调度协程，[tray.go](tray.go) 托盘，[notify.go](notify.go) 通知，[choices.go](choices.go) 标签↔值选项，[view.go](view.go) 界面
- `internal/model`：纯领域逻辑——提醒模型、触发时间计算、设置读写与旧版迁移，不依赖任何 UI 包
- `internal/format`：本地化文案——时间、日期、星期、调度描述行

改动落点：领域逻辑进 `internal/model` 并保持它不引 mygo/UI；依赖区域格式的文案进 `internal/format`；界面组装留在 `view.go`。

## 约定

- 代码注释用英文，界面文案用 zh-CN（硬编码，无 i18n 资源文件）
- 测试与被测代码同包：model / format 的测试在各自包里，视图测试用 `ui.NewTester` 无需窗口
- Git 提交走 [lefthook](lefthook.yml) 的 pre-commit：自动 gofmt 暂存的 `.go` 文件并跑 golangci-lint（克隆后先 `lefthook install`）
- 设置存于 `%AppData%\Reminder\settings.json`，旧版单提醒格式的迁移在 `internal/model` 的 `Load`
