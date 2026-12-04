package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/handler"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/middleware"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/aiprovider"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

// SetupRouter creates and configures a Gin engine with all middleware and
// routes registered. It returns the fully configured engine ready to serve.
func SetupRouter(cfg *config.Config, db *mongo.Database, rdb *redis.Client) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	engine := gin.New()
	// Do not retain Gin's default of trusting every forwarding source.
	// An empty list disables forwarded client IPs, including for direct access.
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		panic("invalid TRUSTED_PROXIES: " + err.Error())
	}

	// Apply global middleware.
	engine.Use(gin.Recovery())
	engine.Use(middleware.Security())
	engine.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	engine.Use(middleware.Logger())
	engine.Use(middleware.Stats())

	// Serve static uploads
	engine.Static("/uploads", cfg.UploadDir)

	// Initialize repositories.
	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	tagRepo := repository.NewTagRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	configRepo := repository.NewSiteConfigRepository(db)
	mediaRepo := repository.NewMediaRepository(db)
	pipelineRepo := repository.NewPipelineRepository(db)
	pipelineLogRepo := repository.NewPipelineLogRepository(db)
	navMenuRepo := repository.NewNavMenuRepository(db)
	loginLogRepo := repository.NewLoginLogRepository(db)

	// Initialize event bus (early, to break circular dependency).
	eventBus := service.NewEventBus()

	// Initialize services.
	authService := service.NewAuthService(userRepo, rdb, cfg)
	articleService := service.NewArticleService(articleRepo, categoryRepo, tagRepo)
	columnRepo := repository.NewColumnRepository(db)
	columnService := service.NewColumnService(columnRepo, articleRepo)
	categoryService := service.NewCategoryService(categoryRepo, articleRepo)
	tagService := service.NewTagService(tagRepo, articleRepo)
	commentService := service.NewCommentService(commentRepo, articleRepo)
	configService := service.NewSiteConfigService(configRepo)
	aiConfig := service.NewAIConfigService(repository.NewAIConfigRepository(db))
	aiClient := aiprovider.NewClient(cfg.AIAllowedPrivateHosts)
	aiWriting := service.NewAIWritingService(aiConfig, aiClient, service.NewWritingLease(rdb))
	aiConfigHandler := handler.NewAIConfigHandler(aiConfig, aiClient, aiWriting)
	aiWritingHandler := handler.NewAIWritingHandler(aiWriting)
	aiEditorHandler := handler.NewAIEditorHandler(service.NewAIEditorService(aiWriting, rdb))

	mediaService := service.NewMediaService(mediaRepo, configService)
	dataAccess := service.NewDataAccessProvider(articleRepo, categoryRepo, tagRepo, commentRepo, configRepo, columnRepo)
	pipelineService := service.NewPipelineService(pipelineRepo, pipelineLogRepo, dataAccess)
	navMenuService := service.NewNavMenuService(navMenuRepo)
	logService := service.NewLogService(loginLogRepo)
	eventBus.SetPipelineService(pipelineService)

	// Initialize handlers.
	healthHandler := handler.NewHealthHandler(db, rdb)
	authHandler := handler.NewAuthHandler(authService, logService, cfg, eventBus)
	articleHandler := handler.NewArticleHandler(articleService, eventBus, configRepo)
	columnHandler := handler.NewColumnHandler(columnService, eventBus)
	categoryHandler := handler.NewCategoryHandler(categoryService, eventBus)
	donationRepo := repository.NewDonationRepository(db)
	donationService := service.NewDonationService(donationRepo)
	donationHandler := handler.NewDonationHandler(donationService, configRepo)
	tagHandler := handler.NewTagHandler(tagService, eventBus)
	commentHandler := handler.NewCommentHandler(commentService, eventBus)
	configHandler := handler.NewSiteConfigHandler(configService)
	uploadHandler := handler.NewUploadHandler(cfg.UploadDir, mediaService, eventBus)
	statHandler := handler.NewStatHandler(db)
	seoHandler := handler.NewSEOHandler(db)
	pipelineHandler := handler.NewPipelineHandler(pipelineService)
	navMenuHandler := handler.NewNavMenuHandler(navMenuService, eventBus)
	logHandler := handler.NewLogHandler(logService)
	imageConfigHandler := handler.NewImageConfigHandler(configService)
	backupService := service.NewBackupService(db, cfg.UploadDir, configService)
	backupHandler := handler.NewBackupHandler(backupService)

	// SEO routes
	engine.GET("/sitemap.xml", seoHandler.Sitemap)
	engine.GET("/robots.txt", seoHandler.Robots)

	// Password verification also happens on comment reads and writes. Share one
	// bucket so switching endpoints or article slugs cannot evade this limit.
	articlePasswordLimit := middleware.RateLimit(rdb, "article-password", 10, time.Minute)
	commentPasswordLimit := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "" {
			articlePasswordLimit(c)
		}
	}

	// Public API routes. Health checks are intentionally outside rate limiting.
	api := engine.Group("/api")
	{
		api.GET("/health", healthHandler.HealthCheck)

		// Auth
		auth := api.Group("/auth")
		{
			auth.POST("/login", middleware.RateLimit(rdb, "login", 5, time.Minute), authHandler.Login)
			auth.POST("/refresh", middleware.RateLimit(rdb, "refresh", 30, time.Minute), authHandler.Refresh)
			// Logout requires a valid access token so it can be blacklisted.
			auth.POST("/logout", middleware.Auth(cfg, rdb), authHandler.Logout)
			auth.GET("/me", middleware.Auth(cfg, rdb), authHandler.CurrentUser)
			auth.PUT("/username", middleware.Auth(cfg, rdb), middleware.RateLimit(rdb, "change-username", 5, time.Minute), authHandler.ChangeUsername)
		}

		// Public content: general abuse protection plus tighter write limits.
		public := api.Group("")
		public.Use(middleware.RateLimit(rdb, "public", 180, time.Minute))
		public.GET("/columns", columnHandler.List)
		public.GET("/columns/:slug", columnHandler.Get)
		public.GET("/columns/:slug/articles", columnHandler.Articles)
		public.GET("/columns/:slug/articles/:articleID/navigation", columnHandler.Navigation)
		public.GET("/articles/:slug/columns", columnHandler.ArticleColumns)
		public.GET("/articles", articleHandler.List)
		public.GET("/articles/:slug", articleHandler.GetBySlug)
		public.POST("/articles/:slug/verify", articlePasswordLimit, articleHandler.VerifyPassword)
		public.POST("/articles/:slug/like", middleware.RateLimit(rdb, "like", 30, time.Minute), articleHandler.Like)
		public.GET("/categories", categoryHandler.List)
		public.GET("/tags", tagHandler.List)
		public.GET("/comments", commentPasswordLimit, commentHandler.GetByArticle)
		public.POST("/comments", middleware.RateLimit(rdb, "comment-create", 5, time.Minute), commentPasswordLimit, commentHandler.Create)
		public.GET("/site-config", configHandler.GetPublic)
		public.GET("/donations", donationHandler.PublicList)
		public.GET("/nav-menus", navMenuHandler.PublicList)
		public.POST("/stats/pageview", middleware.RateLimit(rdb, "pageview", 60, time.Minute), statHandler.RecordPageview)
	}

	// Admin routes (protected).
	admin := engine.Group("/api/admin")
	admin.Use(middleware.Auth(cfg, rdb))
	admin.Use(middleware.RateLimit(rdb, "admin", 120, time.Minute))
	{
		// Column management: independent of the legacy article write payload.
		admin.GET("/columns", columnHandler.AdminList)
		admin.POST("/columns", columnHandler.AdminCreate)
		admin.GET("/columns/:id", columnHandler.AdminGet)
		admin.PUT("/columns/:id", columnHandler.AdminUpdate)
		admin.DELETE("/columns/:id", columnHandler.AdminDelete)
		admin.GET("/columns/:id/articles", columnHandler.AdminArticles)
		admin.PUT("/columns/:id/articles", columnHandler.AdminReplaceArticles)
		admin.PUT("/columns/:id/articles/:articleID", columnHandler.AdminAddArticle)
		admin.DELETE("/columns/:id/articles/:articleID", columnHandler.AdminRemoveArticle)
		admin.GET("/articles/:id/columns", columnHandler.AdminArticleColumns)

		// Article management
		admin.GET("/articles", articleHandler.AdminList)
		admin.GET("/articles/:id", articleHandler.AdminGet)
		admin.POST("/articles", articleHandler.AdminCreate)
		admin.PUT("/articles/:id", articleHandler.AdminUpdate)
		admin.DELETE("/articles/:id", articleHandler.AdminDelete)
		admin.PUT("/articles/:id/status", articleHandler.AdminUpdateStatus)
		admin.PUT("/articles/:id/hidden", articleHandler.AdminToggleHidden)

		// Category management
		admin.GET("/categories", categoryHandler.AdminList)
		admin.POST("/categories", categoryHandler.AdminCreate)
		admin.PUT("/categories/:id", categoryHandler.AdminUpdate)
		admin.DELETE("/categories/:id", categoryHandler.AdminDelete)

		// Tag management
		admin.GET("/tags", tagHandler.AdminList)
		admin.POST("/tags", tagHandler.AdminCreate)
		admin.PUT("/tags/:id", tagHandler.AdminUpdate)
		admin.DELETE("/tags/:id", tagHandler.AdminDelete)

		// Comment management
		admin.GET("/comments", commentHandler.AdminList)
		admin.PUT("/comments/:id/status", commentHandler.AdminUpdateStatus)
		admin.POST("/comments/:id/reply", commentHandler.AdminReply)
		admin.DELETE("/comments/:id", commentHandler.AdminDelete)

		// Site config
		aiAdmin := admin.Group("/ai", middleware.SensitiveJSON(cfg.CORSAllowedOrigins))
		aiAdmin.GET("/config", aiConfigHandler.Get)
		aiAdmin.PUT("/config", aiConfigHandler.Update)
		aiAdmin.GET("/models", aiConfigHandler.Models)
		aiAdmin.POST("/test", middleware.RateLimit(rdb, "ai-test", 5, time.Minute), aiConfigHandler.Test)
		aiAdmin.POST("/chat", aiEditorHandler.Chat)
		aiAdmin.POST("/outline", aiWritingHandler.Stream("outline"))
		aiAdmin.POST("/generate", aiWritingHandler.Stream("generate"))
		admin.GET("/site-config", configHandler.AdminGet)
		admin.PUT("/site-config", configHandler.AdminUpdate)

		// File upload
		admin.POST("/upload", uploadHandler.Upload)
		admin.GET("/upload-policy", uploadHandler.Policy)

		// Media library
		admin.GET("/media", uploadHandler.List)
		admin.DELETE("/media/:id", uploadHandler.Delete)

		// Image hosting config
		admin.GET("/image-config", imageConfigHandler.GetConfig)
		admin.PUT("/image-config", imageConfigHandler.UpdateConfig)
		admin.POST("/image-config/test", imageConfigHandler.TestConnection)

		// Statistics
		admin.GET("/stats/trend", statHandler.GetTrend)
		admin.GET("/stats/hot-articles", statHandler.GetHotArticles)
		admin.GET("/stats/source", statHandler.GetSource)
		admin.GET("/stats/visitor-profile", statHandler.GetVisitorProfile)
		admin.GET("/donations", donationHandler.AdminList)
		admin.POST("/donations", donationHandler.Upsert)
		admin.DELETE("/donations/:id", donationHandler.Delete)
		admin.GET("/stats/recent-visits", statHandler.GetRecentVisits)
		admin.GET("/stats/latest-visit", statHandler.GetLatestVisit)
		admin.GET("/stats/summary", statHandler.GetSummary)
		admin.GET("/stats/article-summary", statHandler.GetArticleSummary)

		// Pipeline management
		admin.GET("/pipelines", pipelineHandler.AdminList)
		admin.GET("/pipelines/:id", pipelineHandler.AdminGet)
		admin.POST("/pipelines", pipelineHandler.AdminCreate)
		admin.PUT("/pipelines/:id", pipelineHandler.AdminUpdate)
		admin.DELETE("/pipelines/:id", pipelineHandler.AdminDelete)
		admin.PUT("/pipelines/:id/toggle", pipelineHandler.AdminToggle)
		admin.GET("/pipelines/:id/logs", pipelineHandler.AdminLogs)
		admin.GET("/pipeline-logs", pipelineHandler.AdminAllLogs)
		admin.DELETE("/pipeline-logs", pipelineHandler.AdminClearAllLogs)
		admin.POST("/pipelines/:id/trigger", pipelineHandler.AdminTrigger)
		admin.POST("/pipelines/test", pipelineHandler.AdminTestRun)

		// Nav menu management
		admin.GET("/nav-menus", navMenuHandler.AdminList)
		admin.POST("/nav-menus", navMenuHandler.AdminCreate)
		admin.PUT("/nav-menus/reorder", navMenuHandler.AdminReorder)
		admin.PUT("/nav-menus/:id", navMenuHandler.AdminUpdate)
		admin.DELETE("/nav-menus/:id", navMenuHandler.AdminDelete)

		// Logs
		admin.GET("/logs/login", logHandler.AdminLoginLogs)
		admin.DELETE("/logs/login", logHandler.AdminClearLoginLogs)
		admin.GET("/logs/system", handler.GetSystemLogs)

		// Backup & Restore
		admin.POST("/backup/create", backupHandler.Create)
		admin.POST("/backup/restore", backupHandler.Restore)
		admin.GET("/backup/status", backupHandler.Status)
	}

	return engine
}
