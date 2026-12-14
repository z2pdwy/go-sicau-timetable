# go-sicau-timetable

川农课表（SICAU Timetable）—— 基于 Go 语言的**无状态单二进制课表服务端**，内嵌适配 PC 与手机浏览器的响应式网页，浏览器通过 WebAssembly 在本地解析课表，解析逻辑移植自 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket)。

> [!WARNING]
> **AI 编程警告**：本项目代码及文档主要由 AI（**Antigravity**）自动生成与实现，可能存在未覆盖到的边界情况或潜在缺陷。在部署到生产环境或公网暴露服务前，请自行审阅源码、核对安全边界并评估使用风险。

## 核心特性

- **单二进制部署**：纯 Go 标准库 + `golang.org/x/text`（`CGO_ENABLED=0`），前端页面通过 `//go:embed` 打包进可执行文件，支持 macOS / Linux / Windows。
- **本地解析，数据存浏览器**：服务器不保存用户课表数据，所有课程、学期设置及主题偏好均保存在访问者本地浏览器的 `localStorage`。
- **多种导入方式（解析预览 → 确认覆盖）**：
  - **HTML 源码 / 文件导入**：支持直接粘贴 HTML 或选择本地 `.html` / `.htm` 文件，自动识别 `GB2312` / `GBK` / `GB18030` 与 `UTF-8` 编码；内置一键提取脚本，支持从 WebVPN / 统一身份认证页面提取课表网格（含同源子页面）。
  - 公开课表请先在浏览器打开，复制或下载后本地导入。已移除服务端 HTML 上传和链接抓取接口。
  - **示例课表**：内置川农示例课表，一键体验效果。
- **川农 10 节次课表渲染（适配 PC + 手机）**：
  - 按川农作息时间（`08:10–21:10`）绘制 7 天 × 10 节网格，支持同课程连排合并、单双周、非本周灰底虚线占位开关、当前时间红线、今日上课状态提示。
  - 手机端支持一屏 7 列**周视图**与单日**日视图**切换，支持浅色 / 深色主题切换。

## 快速运行

首次运行、测试、跨平台构建前，以及每次修改 Go 解析逻辑或升级 Go 后，在仓库根目录运行 `go run ./cmd/buildwasm`。该命令生成匹配的 Go 运行时和压缩解析器，随后由服务端单文件内嵌。

```bash
go run ./cmd/tcb -addr :8080
```

或使用环境变量 / 参数：

```bash
./tcb -addr :8080
# 或
TCB_ADDR=:8080 ./tcb
```

启动后在浏览器打开 `http://127.0.0.1:8080/`。

## 跨平台编译单二进制

```bash
# Linux (amd64)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/tcb ./cmd/tcb

# macOS (Apple Silicon)
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/tcb-darwin-arm64 ./cmd/tcb

# macOS (Intel)
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o dist/tcb-darwin-amd64 ./cmd/tcb

# Windows (amd64)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/tcb-windows-amd64.exe ./cmd/tcb
```

## 油猴插件导出课表 HTML

仓库提供轻量油猴脚本（零网络权限，仅在本地导出 `.html` 或复制源码），支持 **Tampermonkey（篡改猴）**、**Violentmonkey（暴力猴）**、**ScriptCat（脚本猫）**：

1. 安装浏览器油猴扩展后，点击服务首页「导入课表」里的 **「安装油猴脚本」**（`<你的服务地址>/sicau-timetable-importer.user.js`），或直接安装仓库中的 [web/sicau-timetable-importer.user.js](./web/sicau-timetable-importer.user.js)。
2. 在浏览器打开 `jiaowu.sicau.edu.cn` 或 `webvpn.sicau.edu.cn` 正常登录并进入课表页面。
3. 点击页面右下角悬浮窗的 **「下载课表」** 或 **「复制课表」**。课表可能包含课程、教师和教室信息，请勿随意分享。导入时浏览器只请求程序资源，文件内容和粘贴文本在独立 Worker 里解析，失败也不会上传。确认导入后仅将课程和设置写入当前站点的 localStorage，清除站点数据会丢失课表。
4. 回到川农课表网页的「导入课表」弹窗，直接拖入刚下载的 `.html` 文件或粘贴源码，预览确认即可。

## GitHub Actions 自动构建

仓库已配置 [.github/workflows/build.yml](./.github/workflows/build.yml)：

- **按需单平台编译**：打开 GitHub 仓库 → **Actions** → **Build and Release** → 点击右侧 **Run workflow**，在下拉框里只选你需要的单个平台（如 `linux/amd64`、`darwin/arm64`、`windows/amd64`，或选 `all` 全量构建），仅编译所选平台，所有平台共用同一份 WebAssembly 解析器；完成后进入该次运行记录左侧 **摘要（Summary）** 页面最下方的 **Artifacts** 下载 `tcb-binaries`。
- **日常提交检查**：推送到 `main` 分支会生成解析器并运行 `go vet` 和 `go test`，不会重复编译全部平台。
- **正式发布（直接下载无需解压）**：推送 `v*` 版本标签后会自动编译全部 6 个平台并发布到仓库右侧 **Releases** 页面（含 `SHA256SUMS.txt`）：

```bash
git tag v1.0.0
git push origin v1.0.0
```

## 测试

```bash
go test -v ./...
# 可选：将 TCB_BROWSER 设置为 Chrome 或 Edge 可执行文件路径，运行本地浏览器导入测试
go test -count=1 -run TestBrowserImport -v ./internal/server
```

## 贡献与致谢

- **贡献者**：**Antigravity**（AI 编程助手，负责本项目代码实现、测试与文档编写）
- **致谢**：感谢开源项目 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket) 提供的川农教务课表解析规则、作息时间与设计参考。

## 开源协议

本项目延续上游项目 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket) 的开源协议，基于 **MIT License** 开源，详见 [LICENSE](./LICENSE)。
