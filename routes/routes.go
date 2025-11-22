package routes

import (
	"golang-demo/config"
	"golang-demo/controllers"
	"golang-demo/middleware"
	"golang-demo/services"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine, cfg *config.Config) {
	// 初始化服务
	userService := services.NewUserService()
	jwtService := controllers.NewJWTService([]byte(cfg.JWT.Secret))

	// 初始化控制器
	userController := controllers.NewUserController(userService, jwtService)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "服务运行正常",
		})
	})

	// Ping测试
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// API路由组
	api := r.Group("/api/v1")
	{
		// 认证相关路由（不需要token）
		auth := api.Group("/auth")
		{
			auth.POST("/register", userController.Register)
			auth.POST("/login", userController.Login)
		}

		// 用户相关路由（需要token）
		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(jwtService))
		{
			users.GET("/profile", userController.GetProfile)
			users.GET("/:id", userController.GetUserByID)
		}
	}
}

