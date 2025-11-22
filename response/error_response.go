package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Code      int    `json:"code"`       // 业务错误码
	Message   string `json:"message"`    // 中文错误信息
	MessageEn string `json:"message_en"` // 英文错误信息
}

// AbortWithError 抛出业务错误（统一使用HTTP 400状态码）
// 这是主要的错误处理函数，可以在控制器中直接调用
func AbortWithError(c *gin.Context, errorCode ErrorCode) {
	errorInfo := GetErrorInfo(errorCode)

	c.Abort()
	c.JSON(http.StatusBadRequest, ErrorResponse{
		Code:      int(errorInfo.Code),
		Message:   errorInfo.Message,
		MessageEn: errorInfo.MessageEn,
	})
}

// AbortWithUnauthorized 抛出认证错误（使用HTTP 401状态码）
// 用于认证相关的错误，如token缺失、无效、过期等
func AbortWithUnauthorized(c *gin.Context, errorCode ErrorCode) {
	errorInfo := GetErrorInfo(errorCode)

	c.Abort()
	c.JSON(http.StatusUnauthorized, ErrorResponse{
		Code:      int(errorInfo.Code),
		Message:   errorInfo.Message,
		MessageEn: errorInfo.MessageEn,
	})
}

// AbortWithErrorAndMessage 抛出业务错误，并覆盖默认错误信息
// 适用于需要自定义错误信息的场景
func AbortWithErrorAndMessage(c *gin.Context, errorCode ErrorCode, customMessage, customMessageEn string) {
	errorInfo := GetErrorInfo(errorCode)

	// 如果提供了自定义消息，使用自定义消息；否则使用默认消息
	message := customMessage
	if message == "" {
		message = errorInfo.Message
	}

	messageEn := customMessageEn
	if messageEn == "" {
		messageEn = errorInfo.MessageEn
	}

	c.Abort()
	c.JSON(http.StatusBadRequest, ErrorResponse{
		Code:      int(errorInfo.Code),
		Message:   message,
		MessageEn: messageEn,
	})
}

// AbortWithErrorAndDetails 抛出业务错误，并添加详细信息
// 适用于需要额外错误详情的场景
func AbortWithErrorAndDetails(c *gin.Context, errorCode ErrorCode, details interface{}) {
	errorInfo := GetErrorInfo(errorCode)

	c.Abort()
	c.JSON(http.StatusBadRequest, gin.H{
		"code":       int(errorInfo.Code),
		"message":    errorInfo.Message,
		"message_en": errorInfo.MessageEn,
		"details":    details,
	})
}

