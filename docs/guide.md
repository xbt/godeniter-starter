# Godeniter Starter 完整开发与运维指南

本文档补充 `README.md` 中略去的详细配置、演示功能、工程文件清单与打包签名说明。

## 1. 运行模式详解

### 前台开发模式

```bash
go run main.go
```

* 前台首页：`http://127.0.0.1:8080`
* 框架特性全景体验中心：`http://127.0.0.1:8080/features`
* 后台管理中心：`http://127.0.0.1:8080/admin`（默认账号 `admin` / `123456`）

### 服务器后台守护模式

```bash
./dist/app start     # 后台静默启动，记录 PID 至 app.pid，日志输出至 app.log
./dist/app status    # 查看运行状态与 PID
./dist/app restart   # 平滑重启
./dist/app stop      # 优雅停机并清理 PID 文件
tail -f app.log      # 实时查看日志
```

### 桌面系统托盘模式

```bash
go run main.go tray
./dist/app tray
```

* **Windows**：双击 `dist/app.exe` 自动隐藏控制台黑框，右下角托盘常驻，右键弹出菜单、双击打开后台。
* **macOS**：顶部状态栏常驻图标，点击展开管理菜单（打开管理后台、打开应用目录、关于系统、退出程序）。

## 2. 内置计划任务 (`cron`)

脚手架接入 `godeniter/cron` 纯 Go 调度引擎，支持 6 段秒级（`*/15 * * * * *`）、5 段经典分级（`0 3 * * *`）与 `@daily` / `@hourly` / `@every 30s` 宏，内置 Panic 隔离与退出排空：

```go
app.Schedule("heartbeat", "系统运行时心跳巡检", "*/15 * * * * *", func() error {
    return nil
})
app.Schedule("cleanup", "临时缓存模拟清理", "@hourly", func() error {
    return nil
})
```

配套接口：
* `GET /api/v1/cron/jobs`：获取全部任务运行快照。
* `POST /api/v1/cron/trigger/:id`：立即手动触发一次指定任务。

## 3. 动态配置 (`config.json`)

首次运行若不存在 `config.json`，程序会在当前目录自动生成配置模板；SQLite 模式下自动识别 `{random}` 占位符生成随机库名并写回固化，避免默认库名被猜测：

```json
{
  "app": {
    "name": "Godeniter Starter Application",
    "port": ":8080",
    "env": "development",
    "session_key": "godeniter-starter-secret-salt-2026",
    "daemon": false,
    "pid_file": "./app.pid",
    "log_file": "./app.log"
  },
  "database": {
    "driver": "sqlite",
    "dsn": "./data/app_{random}.db",
    "max_open_conns": 1,
    "max_idle_conns": 1,
    "conn_max_lifetime": 300
  },
  "upload": {
    "dir": "./uploads",
    "max_size_mb": 5,
    "allowed_exts": [".jpg", ".png", ".jpeg", ".webp"]
  }
}
```

支持通过环境变量（如 `PORT=:9000`、`DATABASE_DSN="..."`）覆盖配置；切换 MySQL 时将 `driver` 改为 `mysql` 并填写标准 DSN 即可。

## 4. 核心演示能力速查

| 特性分类 | 源码位置 | 说明 |
| :--- | :--- | :--- |
| 特性全景体验中心 | `views/features.html` | 14 项核心能力卡片与在线交互探针 |
| 计划任务调度 | `main.go` / `/api/v1/cron/jobs` | 纯 Go 秒级/分级 Cron 与手动触发 |
| 多存储驱动 | `app/services/storage.go` | `storage.Driver` 抽象，默认本地，内置 WebDAV / S3 / R2 / OSS 示例 |
| 文件上传与校验 | `app/controllers/admin.go` | 5MB 限制、扩展名白名单、自动重命名与预览 |
| 安全头与防嗅探 | `app/middleware/security.go` | `Security()` 安全响应头 + `BlockSensitive()` 403 阻断 |
| Server-Timing | `app/middleware/timer.go` | 注入 `X-Response-Time` 与 W3C `Server-Timing` |
| API Key 鉴权 | `app/middleware/keyauth.go` | 支持 Bearer Token、`X-API-Key` 与 Query 参数 |
| 依赖注入与校验 | `main.go` / `app/models/article.go` | 运行时反射 DI + Struct Tag 自动表单校验 |
| 无侵入 HTML 模板 | `views/detail.html` | `<!--{{ ... }}-->` 原型双击可预览、线上原生渲染 |
| 端到端测试 | `main_test.go` | 覆盖安全头、Panic 恢复、CRUD、上传、403 阻断与 Cron |

## 5. 目录结构清单

* `main.go` / `main_test.go`：入口装配、路由注册与端到端测试。
* `config/`：JSON 配置加载、随机 SQLite 库名固化与单元测试。
* `app/controllers/`：`home.go`、`admin.go`、`auth.go`、`api_article.go`。
* `app/middleware/`：`auth.go`、`security.go`、`timer.go`、`keyauth.go`。
* `app/services/`：`article.go`（内存文章服务与 XSS/脱敏演示）、`storage.go`（多存储工厂）。
* `app/models/`：`article.go`（实体与校验 DTO）。
* `views/`：前台首页、详情页、特性页、登录页、后台管理与表单模板。
* `build.sh` / `build.bat` / `app.ico`：跨平台一键打包脚本与应用图标。

## 6. 单文件打包、图标与 Windows 代码签名

执行 `./build.sh`（macOS/Linux）或 `build.bat`（Windows）自动生成 `dist/app` 与 `dist/app.exe`，脚本会自动检测 `app.ico` 并缝合为 Windows 可执行文件图标。

可选瘦身与自签名防拦截：

```bash
upx --best dist/app.exe
go run github.com/xbt/godeniter/cmd/cert -name "My Studio" -org "My Company" -years 10 -out ./certs
osslsigncode sign -pkcs12 certs/app_codesign.pfx -pass 123456 -in dist/app.exe -out dist/app_signed.exe
```
