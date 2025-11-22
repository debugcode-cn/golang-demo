package response

import (
	"github.com/gin-gonic/gin"
)

// SuccessResponse 成功响应结构
type SuccessResponse struct {
	Code       int         `json:"code"`                 // 成功响应码，固定为0
	Message    string      `json:"message"`              // 成功消息，固定为"ok"
	Data       interface{} `json:"data"`                 // 响应数据，可以是对象或数组
	Pagination *Pagination `json:"pagination,omitempty"` // 分页信息，仅当data为数组时存在
}

// Pagination 分页信息
type Pagination struct {
	Page     int `json:"page"`      // 当前页码
	PageSize int `json:"page_size"` // 每页数量
	Total    int `json:"total"`     // 总记录数
	Pages    int `json:"pages"`     // 总页数
}

// Success 返回成功响应（单个对象）
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, SuccessResponse{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

// SuccessWithPagination 返回成功响应（数组+分页信息）
func SuccessWithPagination(c *gin.Context, data interface{}, page, pageSize, total int) {
	// 计算总页数
	pages := (total + pageSize - 1) / pageSize
	if pages == 0 {
		pages = 1
	}

	c.JSON(200, SuccessResponse{
		Code:    0,
		Message: "ok",
		Data:    data,
		Pagination: &Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
			Pages:    pages,
		},
	})
}

// SuccessCreated 返回创建成功响应（HTTP 201）
func SuccessCreated(c *gin.Context, data interface{}) {
	c.JSON(201, SuccessResponse{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

