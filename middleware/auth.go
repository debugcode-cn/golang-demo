package middleware

import (
	"strings"

	"golang-demo/controllers"
	"golang-demo/response"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware(jwtService *controllers.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.AbortWithUnauthorized(c, response.ErrCodeTokenMissing)
			return
		}

		// 检查Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.AbortWithUnauthorized(c, response.ErrCodeTokenFormatError)
			return
		}

		token := parts[1]

		// 验证token
		claims, err := jwtService.ValidateToken(token)
		if err != nil {
			response.AbortWithUnauthorized(c, response.ErrCodeInvalidToken)
			return
		}

		// 将用户信息存储到上下文中
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
