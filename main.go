package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/api"
	"wechat_upload/internal/config"
	"wechat_upload/internal/database"
	"wechat_upload/internal/middleware"
	"wechat_upload/internal/repository"
	"wechat_upload/internal/wechat"
)

func main() {
	// 加载配置
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置验证失败: %v", err)
	}

	// 设置Gin运行模式
	gin.SetMode(cfg.Server.Mode)

	// 连接数据库
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer database.Close(db)
	database.SetDB(db)

	// 执行数据库迁移
	if err := database.Migrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 创建仓库
	userRepo := repository.NewUserRepository(db)
	wechatRepo := repository.NewWeChatConfigRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	themeRepo := repository.NewThemeRepository(db)
	imageRepo := repository.NewUploadedImageRepository(db)

	// 初始化主题数据（从 theme.json 导入到数据库）
	if err := themeRepo.InitThemesFromJSON(context.Background(), "theme.json"); err != nil {
		log.Fatalf("初始化主题数据失败: %v", err)
	}

	// 加载所有主题到内存
	themes, err := themeRepo.LoadAllThemes(context.Background())
	if err != nil {
		log.Fatalf("加载主题数据失败: %v", err)
	}
	log.Printf("已加载 %d 个主题", len(themes))

	// 创建JWT中间件
	authMiddleware := middleware.NewAuthMiddleware(
		cfg.JWT.Secret,
		userRepo,
		time.Duration(cfg.JWT.ExpiryHours)*time.Hour,
	)

	// 创建限流器：每分钟最多10次请求（登录/注册）
	authRateLimiter := middleware.NewRateLimiter(10, time.Minute)

	// 创建认证处理器
	// 创建 SDK 管理器（按用户配置动态创建 SDK 客户端）
	sdkManager := wechat.NewSDKManager()
	log.Println("SDK管理器已初始化")

	authHandler := api.NewAuthHandler(userRepo, wechatRepo, authMiddleware, sdkManager)

	// 创建文章处理器
	articleHandler := api.NewArticleHandler(articleRepo, themeRepo)

	// 创建主题处理器
	themeHandler := api.NewThemeHandler(themeRepo)

	// 创建图片处理器
	imageHandler := api.NewImageHandler(imageRepo, userRepo, sdkManager)

	// 创建发布处理器
	publishHandler := api.NewPublishHandler(articleRepo, themeRepo, imageRepo, sdkManager)

	// 创建Gin引擎
	router := gin.New()

	// 添加中间件
	router.Use(api.RecoveryMiddleware())
	router.Use(api.LoggerMiddleware())

	// 创建处理器并设置路由（使用SDK管理器，按用户配置）
	handler := api.NewSDKHandler(sdkManager, userRepo)
	handler.SetupRoutes(router)

	// 设置认证路由
	authGroup := router.Group("/api/v1/auth")
	authGroup.Use(middleware.RateLimitMiddleware(authRateLimiter))
	{
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/register", authHandler.Register)
		authGroup.GET("/me", authMiddleware.AuthRequired(), authHandler.GetCurrentUser)
		authGroup.PUT("/wechat-config", authMiddleware.AuthRequired(), authHandler.UpdateWeChatConfig)
	}

	// 设置文章路由（需要认证）
	articleGroup := router.Group("/api/v1/articles")
	articleGroup.Use(authMiddleware.AuthRequired())
	{
		articleGroup.POST("", articleHandler.CreateArticle)
		articleGroup.GET("", articleHandler.ListArticles)
		articleGroup.GET("/:id", articleHandler.GetArticle)
		articleGroup.PUT("", articleHandler.UpdateArticle)
		articleGroup.DELETE("/:id", articleHandler.DeleteArticle)
		articleGroup.POST("/preview", articleHandler.PreviewArticle)
		articleGroup.POST("/publish", publishHandler.PublishArticle)
	}

	// 设置主题路由（需要认证）
	themeGroup := router.Group("/api/v1/themes")
	themeGroup.Use(authMiddleware.AuthRequired())
	{
		themeGroup.GET("", themeHandler.ListThemes)
	}

	// 设置图片路由（需要认证）
	imageGroup := router.Group("/api/v1/images")
	imageGroup.Use(authMiddleware.AuthRequired())
	{
		imageGroup.POST("/upload", imageHandler.UploadImageWithCheck)
		imageGroup.POST("/upload-local", imageHandler.UploadLocalImage)
		imageGroup.GET("", imageHandler.ListImages)
	}

	// 设置素材路由（需要认证）
	materialGroup := router.Group("/api/v1/material")
	materialGroup.Use(authMiddleware.AuthRequired())
	{
		materialGroup.POST("/list", imageHandler.ListMaterials)
		materialGroup.POST("/get", imageHandler.GetMaterial)
		materialGroup.POST("/delete", imageHandler.DeleteMaterial)
		materialGroup.POST("/upload", imageHandler.UploadMaterial)
	}

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: router,
	}

	// 在goroutine中启动服务器
	go func() {
		log.Printf("服务器启动于 %s (模式: %s)", cfg.Server.Addr, cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号以优雅关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务器...")

	// 设置5秒超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 优雅关闭服务器
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务器强制关闭: %v", err)
	}

	log.Println("服务器已退出")
}
