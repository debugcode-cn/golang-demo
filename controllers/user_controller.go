package controllers

import (
	"strconv"

	"golang-demo/models"
	"golang-demo/response"
	"golang-demo/services"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	userService services.UserService
	jwtService  *JWTService
}

// NewUserController 创建用户控制器
func NewUserController(userService services.UserService, jwtService *JWTService) *UserController {
	return &UserController{
		userService: userService,
		jwtService:  jwtService,
	}
}

// Register 用户注册
// @Summary 用户注册
// @Description 注册新用户
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "注册信息"
// @Success 201 {object} response.SuccessResponse{data=models.UserResponse}
// @Failure 400 {object} response.ErrorResponse
// @Router /api/v1/auth/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.AbortWithErrorAndDetails(c, response.ErrCodeInvalidParams, err.Error())
		return
	}

	user, err := uc.userService.Register(&req)
	if err != nil {
		// 根据错误信息判断错误码
		errMsg := err.Error()
		switch errMsg {
		case "用户名已存在":
			response.AbortWithError(c, response.ErrCodeUsernameExists)
		case "邮箱已被注册":
			response.AbortWithError(c, response.ErrCodeEmailExists)
		case "密码加密失败":
			response.AbortWithError(c, response.ErrCodePasswordEncryptFail)
		default:
			response.AbortWithError(c, response.ErrCodeInternalError)
		}
		return
	}

	response.SuccessCreated(c, user)
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取token
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "登录信息"
// @Success 200 {object} response.SuccessResponse{data=models.LoginResponse}
// @Failure 400 {object} response.ErrorResponse
// @Router /api/v1/auth/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.AbortWithErrorAndDetails(c, response.ErrCodeInvalidParams, err.Error())
		return
	}

	user, err := uc.userService.Login(&req)
	if err != nil {
		response.AbortWithError(c, response.ErrCodeInvalidCredentials)
		return
	}

	// 生成JWT token
	token, err := uc.jwtService.GenerateToken(user.ID, user.Username)
	if err != nil {
		response.AbortWithError(c, response.ErrCodeGenerateTokenFail)
		return
	}

	// 返回登录响应
	response.Success(c, models.LoginResponse{
		Token: token,
		User: models.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	})
}

// GetProfile 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 获取当前登录用户的信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=models.UserResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/users/profile [get]
func (uc *UserController) GetProfile(c *gin.Context) {
	// 从中间件中获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		response.AbortWithUnauthorized(c, response.ErrCodeUnauthorized)
		return
	}

	id, ok := userID.(int)
	if !ok {
		response.AbortWithError(c, response.ErrCodeUserIDTypeError)
		return
	}

	user, err := uc.userService.GetUserByID(id)
	if err != nil {
		response.AbortWithError(c, response.ErrCodeUserNotFound)
		return
	}

	response.Success(c, models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}

// GetUserByID 根据ID获取用户信息
// @Summary 根据ID获取用户信息
// @Description 根据用户ID获取用户信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "用户ID"
// @Success 200 {object} response.SuccessResponse{data=models.UserResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (uc *UserController) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.AbortWithError(c, response.ErrCodeInvalidUserID)
		return
	}

	user, err := uc.userService.GetUserByID(id)
	if err != nil {
		response.AbortWithError(c, response.ErrCodeUserNotFound)
		return
	}

	response.Success(c, models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}
