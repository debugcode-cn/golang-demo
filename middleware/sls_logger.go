package middleware

import (
	"fmt"
	"golang-demo/services"
	"time"

	"github.com/gin-gonic/gin"
)

// SLSLoggerMiddleware SLS日志记录中间件
func SLSLoggerMiddleware(slsService *services.SLSService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()

		// 处理请求
		c.Next()

		// 计算请求处理时间
		latency := time.Since(startTime)

		// 收集请求信息和错误信息（不上报响应体内容）
		logData := map[string]string{
			"method":      c.Request.Method,
			"path":        c.Request.URL.Path,
			"query":       c.Request.URL.RawQuery,
			"status_code": fmt.Sprintf("%d", c.Writer.Status()),
			"latency_ms":  fmt.Sprintf("%.2f", float64(latency.Nanoseconds())/1e6),
			"client_ip":   c.ClientIP(),
			"user_agent":  c.Request.UserAgent(),
			"timestamp":   startTime.Format(time.RFC3339),
		}

		// 获取用户ID（如果已认证）
		if userID, exists := c.Get("userID"); exists {
			logData["user_id"] = fmt.Sprintf("%v", userID)
		}

		// 获取用户名（如果已认证）
		if username, exists := c.Get("username"); exists {
			logData["username"] = fmt.Sprintf("%v", username)
		}

		// 获取请求体大小（可选）
		if c.Request.ContentLength > 0 {
			logData["request_size"] = fmt.Sprintf("%d", c.Request.ContentLength)
		}

		// 获取错误信息（如果有）
		if len(c.Errors) > 0 {
			logData["errors"] = c.Errors.String()
		}

		// 发送日志到SLS（非阻塞，使用channel缓冲）
		// 如果channel满了，日志会被丢弃，但不会影响API响应
		_ = slsService.SendLog(logData)
	}
}
