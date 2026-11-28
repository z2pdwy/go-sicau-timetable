# go-sicau-timetable

川农课表（SICAU Timetable）—— 基于 Go 语言的**无状态单二进制课表服务端**，内嵌适配 PC 与手机浏览器的响应式网页，课程表解析逻辑移植自 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket)。

> [!WARNING]
> **AI 编程警告**：本项目代码及文档主要由 AI（**Antigravity**）自动生成与实现，可能存在未覆盖到的边界情况或潜在缺陷。在部署到生产环境或公网暴露服务前，请自行审阅源码、核对安全边界并评估使用风险。

## 核心特性

- **单二进制部署**：纯 Go 标准库 + `golang.org/x/text`（`CGO_ENABLED=0`），前端页面通过 `//go:embed` 打包进可执行文件，支持 macOS / Linux / Windows。
- **服务端无状态，数据存浏览器**：服务器不保存用户课表数据，所有课程、学期设置及主题偏好均保存在访问者本地浏览器的 `localStorage`。
- **多种导入方式（解析预览 → 确认覆盖）**：
  - **HTML 源码 / 文件导入**：支持直接粘贴 HTML 或上传 `.html` / `.htm` 文件，自动识别 `GB2312` / `GBK` / `GB18030` 与 `UTF-8` 编码；内置一键提取脚本，支持从 WebVPN / 统一身份认证页面抓取含同源 `iframe` 的完整源码。
  - **公开课表链接**：支持抓取 `jiaowu.sicau.edu.cn` 公开课表页（如教室课表）。
  - **示例课表**：内置川农示例课表，一键体验效果。
- **川农 10 节次课表渲染（适配 PC + 手机）**：
  - 按川农作息时间（`08:10–21:10`）绘制 7 天 × 10 节网格，支持同课程连排合并、单双周、非本周灰底虚线占位开关、当前时间红线、今日上课状态提示。
  - 手机端支持一屏 7 列**周视图**与单日**日视图**切换，支持浅色 / 深色主题切换。

## 快速运行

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

## GitHub Actions 自动构建

仓库已配置 [.github/workflows/build.yml](./.github/workflows/build.yml)：

- **日常构建**：每次推送到 `main` 分支或在 GitHub Actions 页面点击 **Run workflow**，会自动执行 `go vet` / `go test`，并编译上传 Linux / macOS / Windows（`amd64` 与 `arm64`）共 6 个平台的单二进制构建产物（可在 Workflow 运行详情页的 Artifacts 中下载）。
- **自动发布 Release**：推送 `v*` 版本标签后会自动打包 6 个平台二进制与 `SHA256SUMS.txt` 并发布到 GitHub Releases：

```bash
git tag v1.0.0
git push origin v1.0.0
```

## 测试

```bash
go test -v ./...
```

## 贡献与致谢

- **贡献者**：**Antigravity**（AI 编程助手，负责本项目代码实现、测试与文档编写）
- **致谢**：感谢开源项目 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket) 提供的川农教务课表解析规则、作息时间与设计参考。

## 开源协议

本项目延续上游项目 [GRERAT666708/sicau-pocket](https://github.com/GRERAT666708/sicau-pocket) 的开源协议，基于 **MIT License** 开源，详见 [LICENSE](./LICENSE)。
