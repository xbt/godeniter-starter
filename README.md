# Godeniter Starter

**Godeniter Starter** 是基于 [Godeniter](https://github.com/xbt/godeniter) 的官方标准分层 SSR 脚手架，0 外部依赖，内置博客/内容管理示例、Cron 计划任务、多存储驱动抽象、主动安全防护与跨平台单文件打包。

## 快速上手

```bash
go run main.go
```

启动后默认监听 `http://127.0.0.1:8080`：
- **前台示例首页**：`/`（分页、检索、脱敏展示）
- **框架特性体验中心**：`/features`（在线交互探针）
- **后台管理中心**：`/admin`（默认账号 `admin` / `123456`）

### 后台守护与桌面托盘

```bash
go run main.go start
go run main.go status
go run main.go restart
go run main.go stop
go run main.go tray
```

打包后的 `./dist/app` 与 `./dist/app.exe` 支持相同子命令；Windows 下双击 `dist/app.exe` 会无黑框静默常驻系统托盘。

## 文档与能力导览

| 主题 | 核心内容 | 详细文档 |
| :--- | :--- | :--- |
| 运行模式与配置 | 前台/守护/托盘模式、`config.json`、`{random}` 随机库名、环境变量覆盖 | [`docs/guide.md`](./docs/guide.md) |
| 核心特性演示 | 特性中心、Cron 调度、多存储驱动、上传校验、安全中间件、DI 与模板语法 | [`docs/guide.md`](./docs/guide.md) |
| 目录结构索引 | `config`、`app/controllers`、`app/middleware`、`app/services`、`views` 职责清单 | [`docs/guide.md`](./docs/guide.md) |
| 单文件打包与分发 | `app.ico` 内嵌、跨平台构建与分发说明 | [`docs/guide.md`](./docs/guide.md) |
| 底层框架手册 | 路由、中间件、数据库 ActiveRecord、模板与守护进程规范 | [Godeniter](https://github.com/xbt/godeniter) |

## 构建与测试

```bash
./build.sh
go test ./...
```

Windows 下可执行 `build.bat` 生成 `dist/app.exe`。

## 开源协议

基于 [MIT License](./LICENSE) 开源。
