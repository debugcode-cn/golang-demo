package response

// ErrorCode 业务错误码类型
type ErrorCode int

// 定义业务错误码
const (
	// 通用错误 40010000-40019999
	ErrCodeInvalidParams ErrorCode = 40010001 // 参数错误
	ErrCodeInternalError ErrorCode = 40010002 // 内部错误
	ErrCodeUnauthorized  ErrorCode = 40010003 // 未授权

	// 用户相关错误 40020000-40029999
	ErrCodeUserNotFound        ErrorCode = 40020001 // 用户不存在
	ErrCodeUserAlreadyExists   ErrorCode = 40020002 // 用户已存在
	ErrCodeUsernameExists      ErrorCode = 40020003 // 用户名已存在
	ErrCodeEmailExists         ErrorCode = 40020004 // 邮箱已被注册
	ErrCodeInvalidPassword     ErrorCode = 40020005 // 密码错误
	ErrCodeInvalidCredentials  ErrorCode = 40020006 // 用户名或密码错误
	ErrCodeInvalidToken        ErrorCode = 40020007 // 无效的token
	ErrCodeTokenExpired        ErrorCode = 40020008 // token已过期
	ErrCodeTokenMissing        ErrorCode = 40020009 // 未提供认证token
	ErrCodeTokenFormatError    ErrorCode = 40020010 // token格式错误
	ErrCodePasswordEncryptFail ErrorCode = 40020011 // 密码加密失败
	ErrCodeInvalidUserID       ErrorCode = 40020012 // 无效的用户ID
	ErrCodeUserIDTypeError     ErrorCode = 40020013 // 用户ID类型错误
	ErrCodeGenerateTokenFail   ErrorCode = 40020014 // 生成token失败
)

// ErrorInfo 错误信息结构
type ErrorInfo struct {
	Code      ErrorCode `json:"code"`
	Message   string    `json:"message"`
	MessageEn string    `json:"message_en"`
}

// errorCodeMap 错误码映射表
var errorCodeMap = map[ErrorCode]ErrorInfo{
	// 通用错误
	ErrCodeInvalidParams: {
		Code:      ErrCodeInvalidParams,
		Message:   "参数错误",
		MessageEn: "Invalid parameters",
	},
	ErrCodeInternalError: {
		Code:      ErrCodeInternalError,
		Message:   "内部错误",
		MessageEn: "Internal error",
	},
	ErrCodeUnauthorized: {
		Code:      ErrCodeUnauthorized,
		Message:   "未授权",
		MessageEn: "Unauthorized",
	},

	// 用户相关错误
	ErrCodeUserNotFound: {
		Code:      ErrCodeUserNotFound,
		Message:   "用户不存在",
		MessageEn: "User not found",
	},
	ErrCodeUserAlreadyExists: {
		Code:      ErrCodeUserAlreadyExists,
		Message:   "用户已存在",
		MessageEn: "User already exists",
	},
	ErrCodeUsernameExists: {
		Code:      ErrCodeUsernameExists,
		Message:   "用户名已存在",
		MessageEn: "Username already exists",
	},
	ErrCodeEmailExists: {
		Code:      ErrCodeEmailExists,
		Message:   "邮箱已被注册",
		MessageEn: "Email already registered",
	},
	ErrCodeInvalidPassword: {
		Code:      ErrCodeInvalidPassword,
		Message:   "密码错误",
		MessageEn: "Invalid password",
	},
	ErrCodeInvalidCredentials: {
		Code:      ErrCodeInvalidCredentials,
		Message:   "用户名或密码错误",
		MessageEn: "Invalid username or password",
	},
	ErrCodeInvalidToken: {
		Code:      ErrCodeInvalidToken,
		Message:   "无效的token",
		MessageEn: "Invalid token",
	},
	ErrCodeTokenExpired: {
		Code:      ErrCodeTokenExpired,
		Message:   "token已过期",
		MessageEn: "Token expired",
	},
	ErrCodeTokenMissing: {
		Code:      ErrCodeTokenMissing,
		Message:   "未提供认证token",
		MessageEn: "Authentication token missing",
	},
	ErrCodeTokenFormatError: {
		Code:      ErrCodeTokenFormatError,
		Message:   "token格式错误，应为: Bearer <token>",
		MessageEn: "Token format error, should be: Bearer <token>",
	},
	ErrCodePasswordEncryptFail: {
		Code:      ErrCodePasswordEncryptFail,
		Message:   "密码加密失败",
		MessageEn: "Password encryption failed",
	},
	ErrCodeInvalidUserID: {
		Code:      ErrCodeInvalidUserID,
		Message:   "无效的用户ID",
		MessageEn: "Invalid user ID",
	},
	ErrCodeUserIDTypeError: {
		Code:      ErrCodeUserIDTypeError,
		Message:   "用户ID类型错误",
		MessageEn: "User ID type error",
	},
	ErrCodeGenerateTokenFail: {
		Code:      ErrCodeGenerateTokenFail,
		Message:   "生成token失败",
		MessageEn: "Failed to generate token",
	},
}

// GetErrorInfo 获取错误信息
func GetErrorInfo(code ErrorCode) ErrorInfo {
	if info, ok := errorCodeMap[code]; ok {
		return info
	}
	// 如果错误码不存在，返回默认错误信息
	return ErrorInfo{
		Code:      code,
		Message:   "未知错误",
		MessageEn: "Unknown error",
	}
}

// RegisterErrorCode 注册自定义错误码（允许动态添加错误码）
func RegisterErrorCode(code ErrorCode, message, messageEn string) {
	errorCodeMap[code] = ErrorInfo{
		Code:      code,
		Message:   message,
		MessageEn: messageEn,
	}
}
