package main

import (
	"flag"
	"log"
	"strings"

	"golang-demo/config"
	_ "golang-demo/docs" // Swagger文档
	"golang-demo/middleware"
	"golang-demo/routes"
	"golang-demo/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Golang Demo API
// @version         1.0
// @description     这是一个使用Gin框架构建的Go语言Web应用示例项目
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.example.com/support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description 使用 "Bearer {token}" 格式，例如: "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config.yaml", "配置文件路径或URL（支持http://或https://）")
	flag.Parse()

	// 加载配置文件（支持本地文件或HTTP URL）
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 显示配置来源
	if strings.HasPrefix(*configPath, "http://") || strings.HasPrefix(*configPath, "https://") {
		log.Printf("配置文件从URL加载成功: %s", *configPath)
	} else {
		log.Printf("配置文件从本地文件加载成功: %s", *configPath)
	}

	// 初始化SLS服务（如果启用）
	var slsService *services.SLSService
	if cfg.SLS.Enabled {
		slsService, err = services.NewSLSService(&cfg.SLS)
		if err != nil {
			log.Printf("警告: SLS服务初始化失败，将不会记录日志到SLS: %v", err)
		} else {
			log.Println("SLS日志服务初始化成功")
			// 注意：不主动关闭SLS服务
			// 原因：
			// 1. 使用快速关闭时，只是丢弃日志，没有实际意义
			// 2. 程序退出时，操作系统会自动回收所有资源（goroutine、channel等）
			// 3. SLS Producer内部资源也会被操作系统回收
			// 如果需要优雅关闭，可以取消注释下面的代码：
			// defer slsService.Close()
		}
	} else {
		log.Println("SLS日志服务未启用（在配置文件中设置 sls.enabled: true 以启用）")
	}

	// 创建Gin路由引擎
	r := gin.Default()

	// 添加中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// 如果SLS服务初始化成功，添加SLS日志中间件
	if slsService != nil {
		r.Use(middleware.SLSLoggerMiddleware(slsService))
		log.Println("SLS日志中间件已启用")
	}

	// 设置路由（传入配置）
	routes.SetupRoutes(r, cfg)

	// Swagger文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 启动服务器
	port := cfg.Server.Port
	log.Printf("服务器启动在端口 %s", port)
	log.Printf("健康检查: http://localhost%s/health", port)
	log.Printf("Swagger文档: http://localhost%s/swagger/index.html", port)
	log.Printf("API文档示例:")
	log.Printf("  注册: POST http://localhost%s/api/v1/auth/register", port)
	log.Printf("  登录: POST http://localhost%s/api/v1/auth/login", port)
	log.Printf("  获取个人信息: GET http://localhost%s/api/v1/users/profile (需要Bearer token)", port)

	if err := r.Run(port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
