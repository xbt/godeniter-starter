package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"time"

	"github.com/xbt/godeniter"
	"github.com/xbt/godeniter/boot"
	"github.com/xbt/godeniter/daemon"
	"github.com/xbt/godeniter/middleware"
	"github.com/xbt/godeniter/session"
	"godeniter-starter/app/controllers"
	appMiddleware "godeniter-starter/app/middleware"
	"godeniter-starter/app/services"
	"godeniter-starter/config"
)

//go:embed views/*
var viewsFS embed.FS

//go:embed app.ico
var appIcoBytes []byte

// setupApp 初始化 Godeniter 引擎并挂载所有中间件、模板和路由 (便于测试与复用)
func setupApp(cfg *config.Config) *godeniter.Engine {
	// 确保本地上传与数据目录存在
	_ = os.MkdirAll(cfg.Upload.Dir+"/images", 0755)
	_ = os.MkdirAll("./data", 0755)

	// 初始化 Godeniter 经典引擎 (内置 Logger、Recovery 与优雅停机)
	app := godeniter.Classic()

	// 挂载全局中间件流水线 (展示洋葱圈模型、耗时追踪与安全防护标头)
	app.Use(appMiddleware.ResponseTimer())
	app.Use(appMiddleware.BlockSensitiveFiles())
	app.Use(appMiddleware.SecurityHeaders())
	app.Use(middleware.CORS())
	store := session.NewCookieStore(cfg.App.SessionKey)
	app.Use(godeniter.Session(store, "starter_sess"))

	// 静态文件目录映射 (支持本地物理文件与上传文件分发)
	app.Static("/uploads", cfg.Upload.Dir)

	// 注册全局视图模板辅助函数 (通过 app.SetFuncMap 链式调用)
	app.SetFuncMap(template.FuncMap{
		"formatDate": func(t time.Time, layout string) string {
			if layout == "" {
				layout = "2006-01-02 15:04"
			}
			return t.Format(layout)
		},
	})

	// 加载内嵌 HTML 服务端模板 (原生内置 <!--{{ ... }}--> 无侵入注释模板支持与单文件打包)
	subViews, err := fs.Sub(viewsFS, "views")
	if err == nil {
		app.LoadHTMLFS(subViews, "*.html")
	}

	// 浏览器 Favicon 图标路由 (内嵌单文件打包，返回 0 依赖自定义 ICO)
	app.Get("/favicon.ico", func(c *godeniter.Context) {
		c.Data(http.StatusOK, "image/x-icon", appIcoBytes)
	})


	// 注册业务服务与控制器依赖注入 (DI 容器)
	articleSvc := services.NewArticleService()
	app.Map(articleSvc)
	app.Map(cfg)

	homeCtrl := &controllers.HomeController{}
	authCtrl := &controllers.AuthController{}
	adminCtrl := &controllers.AdminController{}
	articleAPICtrl := &controllers.ArticleAPIController{}

	// 7. 注册计划任务调度示例 (展示 godeniter 原生内置秒级与分级 Cron 引擎能力)
	_, _ = app.Schedule("heartbeat", "系统运行时心跳巡检", "*/15 * * * * *", func() error {
		return nil
	})
	_, _ = app.Schedule("cleanup", "临时缓存模拟清理", "@hourly", func() error {
		return nil
	})

	// 8. 注册 Web 页面路由 (服务端渲染 SSR)
	app.Get("/", homeCtrl.Index)
	app.Get("/features", homeCtrl.Features)
	app.Get("/article/:id", homeCtrl.Detail)
	app.Get("/demo/panic", homeCtrl.PanicDemo)
	app.Get("/login", authCtrl.LoginForm)
	app.Post("/login", authCtrl.LoginSubmit)
	app.Get("/logout", authCtrl.Logout)

	// 9. 注册后台文章管理 CRUD 路由分组 (使用中间件路由守卫 AuthRequired 统一权限校验)
	admin := app.Group("/admin", appMiddleware.AuthRequired())
	{
		admin.Get("", adminCtrl.List)
		admin.Get("/articles", adminCtrl.List)
		admin.Get("/articles/create", adminCtrl.CreateForm)
		admin.Post("/articles/create", adminCtrl.CreateSubmit)
		admin.Get("/articles/edit/:id", adminCtrl.EditForm)
		admin.Post("/articles/edit/:id", adminCtrl.EditSubmit)
		admin.Get("/articles/delete/:id", adminCtrl.Delete)
	}

	// 10. 注册 RESTful API 路由分组 (/api/v1)
	api := app.Group("/api/v1")
	{
		api.Get("/articles", articleAPICtrl.List)
		api.Get("/articles/:id", articleAPICtrl.Detail)
		api.Post("/articles", articleAPICtrl.Create)
		api.Delete("/articles/:id", articleAPICtrl.Delete)
		api.Post("/upload", articleAPICtrl.Upload)
		api.Get("/cron/jobs", func(c *godeniter.Context) {
			c.Success(app.Cron.Jobs())
		})
		triggerHandler := func(c *godeniter.Context) {
			jobID := c.Param("id")
			err := app.Cron.Trigger(jobID)
			if err != nil {
				c.Fail(400, err.Error())
				return
			}
			c.Success(godeniter.H{"message": "任务触发成功: " + jobID, "job_id": jobID})
		}
		api.Post("/cron/trigger/:id", triggerHandler)
		api.Get("/cron/trigger/:id", triggerHandler)
		api.Get("/storage/status", func(c *godeniter.Context) {
			c.Success(godeniter.H{
				"current_driver": "local",
				"upload_dir":     cfg.Upload.Dir,
				"supported_drivers": []godeniter.H{
					{"driver": "local", "name": "Local 本地磁盘驱动", "status": "active", "desc": "零外部依赖，极速本地读写"},
					{"driver": "webdav", "name": "WebDAV 云盘/NAS 驱动", "status": "supported", "desc": "原生 HTTP WebDAV 协议，支持群晖 NAS、Nextcloud、坚果云"},
					{"driver": "s3", "name": "Amazon S3 / MinIO 驱动", "status": "supported", "desc": "手写纯标准库 SigV4 认证，0-SDK 依赖，兼容 Cloudflare R2 / 阿里云 OSS"},
				},
			})
		})
	}

	// 11. 自定义 404 未命中页面
	app.NotFound = func(c *godeniter.Context) {
		c.Fail(40400, fmt.Sprintf("接口或页面不存在: [%s %s]", c.Method, c.Path))
	}

	return app
}

func main() {
	boot.Prepare()
	cfg := config.LoadConfig()
	app := setupApp(cfg)
	_ = boot.Run(app, boot.Options{
		Addr:      cfg.App.Port,
		Title:     "Godeniter",
		Tooltip:   fmt.Sprintf("%s (%s)", cfg.App.Name, cfg.App.Port),
		Version:   "v1.0.0",
		IconBytes: appIcoBytes,
		Daemon: daemon.Config{
			Daemon:  cfg.App.Daemon,
			PIDFile: cfg.App.PIDFile,
			LogFile: cfg.App.LogFile,
		},
	})
}
