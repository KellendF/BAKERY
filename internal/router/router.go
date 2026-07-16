package router

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"bakery-backend/internal/config"
	"bakery-backend/internal/handler"
	"bakery-backend/internal/middleware"
	"bakery-backend/internal/repository"
	"bakery-backend/internal/scheduler"
	"bakery-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// New 装配所有依赖并注册路由，是「组合根（Composition Root）」。
// 团队约定：所有 wiring 只发生在这里，业务代码不关心依赖怎么来。
func New(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg.App.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.NewCORS())

	// ---- 仓储层 ----
	userRepo := repository.NewUserRepo(db)
	materialRepo := repository.NewMaterialRepo(db)
	recipeRepo := repository.NewRecipeRepo(db)
	prodRepo := repository.NewProductionRepo(db)
	posRepo := repository.NewPOSRepo(db)
	notiRepo := repository.NewNotificationRepo(db)
	settingRepo := repository.NewSystemSettingRepo(db)

	// ---- 服务层 ----
	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.Expire)
	invSvc := service.NewInventoryService(db, materialRepo)
	recipeSvc := service.NewRecipeService(recipeRepo, materialRepo)
	prodSvc := service.NewProductionService(prodRepo)
	importSvc := service.NewImportService(posRepo)
	notiSvc := service.NewNotificationService(notiRepo, invSvc)
	settingSvc := service.NewSettingsService(settingRepo)

	// ---- Handler 层 ----
	authH := handler.NewAuthHandler(authSvc)
	invH := handler.NewInventoryHandler(invSvc)
	recipeH := handler.NewRecipeHandler(recipeSvc)
	prodH := handler.NewProductionHandler(prodSvc)
	importH := handler.NewImportHandler(importSvc)
	notiH := handler.NewNotificationHandler(notiSvc)
	settingH := handler.NewSystemSettingsHandler(settingSvc)
	dashH := handler.NewDashboardHandler(invSvc, recipeSvc, prodSvc)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		// 公开接口
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/register",
			middleware.NewAuth(cfg.JWT.Secret),
			middleware.RequireRole("admin"),
			authH.Register,
		)

		// 受保护接口
		authed := api.Group("")
		authed.Use(middleware.NewAuth(cfg.JWT.Secret))
		{
			inv := authed.Group("/inventory")
			inv.POST("/inbound", invH.Inbound)
			inv.POST("/outbound", invH.Outbound)
			inv.POST("/check", invH.Check)
			inv.GET("", invH.List)
			inv.GET("/stock-ins", invH.StockIns)
			inv.GET("/stock-outs", invH.StockOuts)
			inv.GET("/alerts/safety", invH.SafetyAlert)
			inv.GET("/alerts/expiry", invH.ExpiryAlert)

			mat := authed.Group("/materials")
			mat.POST("", recipeH.CreateMaterial)
			mat.PUT("/:id", recipeH.UpdateMaterial)
			mat.GET("", recipeH.ListMaterials)

			prod := authed.Group("/products")
			prod.POST("", recipeH.CreateProduct)
			prod.PUT("/:id", recipeH.UpdateProduct)
			prod.GET("", recipeH.ListProducts)

			rec := authed.Group("/recipes")
			rec.POST("", recipeH.CreateRecipe)
			rec.PUT("/:id", recipeH.UpdateRecipe)
			rec.GET("", recipeH.ListRecipes)
			rec.GET("/:id/cost", recipeH.RecipeCost)
			rec.GET("/:id/items", recipeH.RecipeItems)

			p := authed.Group("/production")
			p.POST("", prodH.Create)
			p.PUT("/:id/status", prodH.UpdateStatus)
			p.GET("", prodH.List)

			imp := authed.Group("/import")
			imp.GET("/template", importH.Template)
			imp.POST("/preview", importH.Preview)
			imp.POST("/execute", importH.Execute)

			// 系统配置 / 预警通知：读取任意登录用户可见；增删改/测试/推送限管理员。
			noti := authed.Group("/notifications")
			noti.GET("", notiH.List)
			noti.POST("", middleware.RequireRole("admin"), notiH.Create)
			noti.PUT("/:id", middleware.RequireRole("admin"), notiH.Update)
			noti.DELETE("/:id", middleware.RequireRole("admin"), notiH.Delete)
			noti.POST("/test/:id", middleware.RequireRole("admin"), notiH.Test)
			noti.POST("/push-alerts", middleware.RequireRole("admin"), notiH.PushAlerts)

			// 系统设置：读取任意登录用户可见；更新限管理员。
			sys := authed.Group("/system/settings")
			sys.GET("", settingH.Get)
			sys.PUT("", middleware.RequireRole("admin"), settingH.Update)

			authed.GET("/dashboard/overview", dashH.Overview)
		}
	}

	// 启动「自动预警推送」进程内调度器：按系统设置的时间点定时调 PushAlerts。
	// 用独立 goroutine 运行，程序退出由 main 控制（此处以 background context 常驻）。
	go scheduler.New(
		settingSvc,
		func() error {
			_, err := notiSvc.PushAlerts()
			return err
		},
	).Start(context.Background())

	// 生产托管：若配置了前端静态目录且存在，则把未命中 /api 的请求当作 SPA 处理。
	// 这样单个 Go 二进制即可同时提供 API 与前端页面（Windows 打包后开箱即用）。
	if cfg.Web.Root != "" {
		if info, err := os.Stat(cfg.Web.Root); err == nil && info.IsDir() {
			r.NoRoute(serveSPA(cfg.Web.Root))
		}
	}

	return r
}

// serveSPA 返回一个 gin 兜底 handler：托管前端单页应用（SPA）。
// 规则：/api 开头的路径一律 404（交给既有 API 路由语义）；其余路径优先返回真实文件，
// 文件不存在则回退到 index.html，保证浏览器刷新/直接访问子路由不 404。
// 防目录穿越：拒绝包含 ".." 的路径片段。
func serveSPA(root string) gin.HandlerFunc {
	fs := http.FileServer(http.Dir(root))
	return func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, "/api") {
			c.Status(http.StatusNotFound)
			return
		}
		rel := strings.TrimPrefix(reqPath, "/")
		if rel != "" && !strings.Contains(rel, "..") {
			candidate := filepath.Join(root, filepath.Clean(rel))
			if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
				fs.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		// SPA 回退：返回 index.html（由 http.Dir 内部再次做安全校验，避免穿越）
		c.Request.URL.Path = "/"
		fs.ServeHTTP(c.Writer, c.Request)
	}
}
