# Golang Demo - Gin框架MVC项目

这是一个使用Gin框架构建的Go语言Web应用示例项目，采用MVC（Model-View-Controller）设计模式。

## 功能特性

- ✅ MVC架构设计（Model-View-Controller）
- ✅ 用户注册功能
- ✅ 用户登录功能（JWT认证）
- ✅ 密码加密（bcrypt）
- ✅ JWT Token认证中间件
- ✅ RESTful API设计
- ✅ 健康检查接口
- ✅ 日志和错误恢复中间件
- ✅ **统一的错误处理和成功响应**
- ✅ **业务错误码系统（支持中英文）**
- ✅ **配置文件系统（支持本地文件和HTTP URL）**
- ✅ **阿里云SLS日志记录（可选）**
- ✅ **Swagger API文档（自动生成）**

## 项目结构

```
golang-demo/
├── main.go                 # 主程序入口
├── go.mod                  # Go模块依赖管理
├── go.sum                  # 依赖校验文件
├── README.md               # 项目说明文档
├── config.yaml             # 配置文件（不提交到版本库）
├── config.yaml.example     # 配置文件示例
├── config/                 # 配置管理
│   └── config.go          # 配置加载和验证
├── models/                 # 数据模型层
│   └── user.go            # 用户模型
├── services/               # 业务逻辑层
│   ├── user_service.go    # 用户服务
│   └── sls_service.go     # 阿里云SLS日志服务
├── controllers/            # 控制器层
│   ├── user_controller.go # 用户控制器
│   └── jwt_service.go     # JWT服务
├── middleware/             # 中间件
│   ├── auth.go            # 认证中间件
│   └── sls_logger.go      # SLS日志记录中间件
├── response/               # 响应处理
│   ├── error_codes.go     # 错误码定义
│   ├── error_response.go  # 错误响应处理
│   └── success_response.go # 成功响应处理
├── routes/                 # 路由配置
│   └── routes.go          # 路由设置
└── docs/                   # Swagger文档（自动生成）
    ├── docs.go            # Swagger文档代码
    ├── swagger.json       # Swagger JSON文档
    └── swagger.yaml       # Swagger YAML文档
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置文件

复制配置文件示例并填写实际配置：

```bash
cp config.yaml.example config.yaml
```

编辑 `config.yaml` 文件：

```yaml
# 服务器配置
server:
  port: ":8080"

# JWT配置
jwt:
  secret: "your-secret-key-change-in-production"

# 阿里云SLS日志服务配置（可选）
sls:
  enabled: false
  endpoint: ""
  access_key_id: ""
  access_key_secret: ""
  project_name: ""
  logstore_name: "gin-access-log"
```

### 3. 运行项目

```bash
# 使用默认配置文件（默认路径为当前目录下的 config.yaml）
go run main.go

# 或指定配置文件路径
go run main.go -config config.yaml

# 或从HTTP URL加载配置
go run main.go -config http://example.com/config.yaml
```

**默认配置说明：**
- 默认配置文件路径：当前目录下的 `config.yaml`（在 `main.go` 中定义）
- 如果 `config.yaml` 不存在，程序会报错并提示参考 `config.yaml.example` 创建配置文件
- 配置文件中未设置的项会使用代码中的默认值（在 `config/config.go` 的 `setDefaults` 函数中定义）：
  - 服务器端口：`:8080`
  - SLS Logstore名称：`gin-access-log`
  - SLS Source：`gin-server`

服务器将在 `http://localhost:8080` 启动

### 3. 生成Swagger文档

如果修改了API接口，需要重新生成Swagger文档：

```bash
swag init
```

或者使用go run方式：

```bash
go run github.com/swaggo/swag/cmd/swag@latest init
```

### 4. 访问Swagger文档

启动服务后，访问：`http://localhost:8080/swagger/index.html`

## API接口文档

### 统一响应格式

#### 成功响应格式

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    // 响应数据（对象或数组）
  },
  "pagination": {  // 仅当data为数组时存在
    "page": 1,
    "page_size": 10,
    "total": 100,
    "pages": 10
  }
}
```

#### 错误响应格式

**业务错误（HTTP 400）：**
```json
{
  "code": 40020001,
  "message": "用户不存在",
  "message_en": "User not found"
}
```

**认证错误（HTTP 401）：**
```json
{
  "code": 40020007,
  "message": "无效的token",
  "message_en": "Invalid token"
}
```

### 1. 健康检查

```bash
curl http://localhost:8080/health
```

**响应示例：**
```json
{
  "status": "ok",
  "message": "服务运行正常"
}
```

### 2. 用户注册

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
  }'
```

**请求参数：**
- `username`: 用户名（3-20个字符）
- `email`: 邮箱地址（必须为有效邮箱格式）
- `password`: 密码（至少6个字符）

**成功响应示例：**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**错误响应示例：**
```json
{
  "code": 40020003,
  "message": "用户名已存在",
  "message_en": "Username already exists"
}
```

### 3. 用户登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "123456"
  }'
```

**请求参数：**
- `username`: 用户名
- `password`: 密码

**成功响应示例：**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  }
}
```

**错误响应示例：**
```json
{
  "code": 40020006,
  "message": "用户名或密码错误",
  "message_en": "Invalid username or password"
}
```

### 4. 获取当前用户信息（需要认证）

```bash
curl http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**成功响应示例：**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**认证错误响应示例：**
```json
{
  "code": 40020009,
  "message": "未提供认证token",
  "message_en": "Authentication token missing"
}
```

### 5. 根据ID获取用户信息（需要认证）

```bash
curl http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## 技术栈

- **Go 1.21+** - 编程语言
- **Gin** - Web框架
- **JWT (golang-jwt/jwt/v5)** - JWT Token认证
- **bcrypt (golang.org/x/crypto)** - 密码加密
- **阿里云SLS SDK** - 日志服务（可选）
- **Swagger (swaggo/swag)** - API文档生成

## MVC架构说明

### Model（模型层）
- 定义数据结构和请求/响应模型
- 位置：`models/` 目录

### View（视图层）
- 在RESTful API中，视图层由JSON响应表示
- 通过Controller返回统一的JSON数据格式

### Controller（控制器层）
- 处理HTTP请求和响应
- 调用Service层处理业务逻辑
- 使用统一的响应处理函数
- 位置：`controllers/` 目录

### Service（服务层）
- 处理业务逻辑
- 数据验证和处理
- 位置：`services/` 目录

### Middleware（中间件）
- 处理跨切面关注点（如认证、日志等）
- 位置：`middleware/` 目录

### Routes（路由）
- 配置API路由
- 位置：`routes/` 目录

### Response（响应处理）
- 统一的成功和错误响应处理
- 业务错误码管理
- 位置：`response/` 目录

## 错误码系统

### 错误码范围

- **通用错误**: 40010000-40019999
- **用户相关错误**: 40020000-40029999

### 常用错误码

| 错误码 | 说明 | HTTP状态码 |
|--------|------|-----------|
| 40010001 | 参数错误 | 400 |
| 40010002 | 内部错误 | 400 |
| 40010003 | 未授权 | 401 |
| 40020001 | 用户不存在 | 400 |
| 40020003 | 用户名已存在 | 400 |
| 40020006 | 用户名或密码错误 | 400 |
| 40020007 | 无效的token | 401 |
| 40020009 | 未提供认证token | 401 |

### 使用示例

```go
// 成功响应
response.Success(c, user)
response.SuccessCreated(c, user)
response.SuccessWithPagination(c, users, page, pageSize, total)

// 业务错误（HTTP 400）
response.AbortWithError(c, response.ErrCodeUserNotFound)

// 认证错误（HTTP 401）
response.AbortWithUnauthorized(c, response.ErrCodeInvalidToken)

// 带详情的错误
response.AbortWithErrorAndDetails(c, response.ErrCodeInvalidParams, err.Error())
```

## 配置文件

### 配置文件格式

支持YAML格式的配置文件，可以从本地文件或HTTP URL加载。

### 配置项说明

```yaml
# 服务器配置
server:
  port: ":8080"  # 服务器监听端口

# JWT配置
jwt:
  secret: "your-secret-key"  # JWT签名密钥

# 阿里云SLS日志服务配置（可选）
sls:
  enabled: false              # 是否启用
  endpoint: ""                 # SLS服务端点
  access_key_id: ""            # 访问密钥ID
  access_key_secret: ""        # 访问密钥Secret
  project_name: ""             # 项目名称
  logstore_name: "gin-access-log"  # Logstore名称
  topic: ""                    # 日志主题（可选）
  source: "gin-server"         # 日志来源（可选）
```

### 配置文件加载

```bash
# 从本地文件加载（默认）
go run main.go -config config.yaml

# 从HTTP URL加载
go run main.go -config http://example.com/config.yaml

# 从HTTPS URL加载
go run main.go -config https://example.com/config.yaml
```

## 日志系统

### SLS日志记录

项目支持将请求日志记录到阿里云SLS（Simple Log Service）。

#### 记录的日志字段

- `method` - HTTP方法
- `path` - 请求路径
- `query` - 查询参数
- `status_code` - HTTP状态码
- `latency_ms` - 请求处理时间（毫秒）
- `client_ip` - 客户端IP
- `user_agent` - 用户代理
- `timestamp` - 时间戳
- `user_id` - 用户ID（如果已认证）
- `username` - 用户名（如果已认证）
- `request_size` - 请求体大小
- `errors` - 错误信息（如果有）

#### 启用SLS日志

1. 在 `config.yaml` 中配置SLS信息
2. 设置 `sls.enabled: true`
3. 填写SLS相关配置项

#### 性能优化

- 使用channel缓冲队列，完全解耦
- 异步发送日志，不影响API响应时间
- 日志发送失败不会阻塞请求

## 安全说明

⚠️ **重要提示：**

1. **JWT密钥**：
   - 从配置文件读取，不再硬编码
   - 生产环境请使用强随机密钥
   - 定期轮换密钥

2. **配置文件安全**：
   - `config.yaml` 已添加到 `.gitignore`
   - 不要将配置文件提交到版本库
   - 生产环境建议使用环境变量或配置中心

3. **密码安全**：
   - 密码使用bcrypt加密存储
   - 密码不会在响应中返回

4. **Token过期时间**：
   - 当前设置为24小时
   - 可根据需求调整

## 开发说明

- 默认运行在8080端口（可在配置文件中修改）
- 使用Gin的默认日志和恢复中间件
- 所有API响应为统一的JSON格式
- 需要认证的接口需要在请求头中携带：`Authorization: Bearer <token>`
- 业务错误统一返回HTTP 400状态码
- 认证错误返回HTTP 401状态码

## Swagger API文档

### 访问文档

启动服务后，访问 Swagger UI：
```
http://localhost:8080/swagger/index.html
```

### 更新文档

当新增或修改API接口后，需要按照以下3个步骤更新Swagger文档：

#### 步骤 1：在新增接口上添加 Swagger 注释

在控制器函数上方添加Swagger注释，参考现有接口的注释格式：

```go
// 函数名 函数说明
// @Summary 接口摘要（简短描述）
// @Description 接口详细描述
// @Tags 标签名（用于分组，如"用户"、"订单"等）
// @Accept json（或 form-data、multipart/form-data等）
// @Produce json
// @Param 参数名 参数位置 参数类型 是否必需 "参数说明"
// @Success HTTP状态码 {object} 响应类型
// @Failure HTTP状态码 {object} 错误响应类型
// @Security BearerAuth（如果需要认证）
// @Router 路由路径 [请求方法]
func (uc *UserController) YourNewFunction(c *gin.Context) {
    // 函数实现
}
```

**注释示例：**

- 普通接口（无需认证）：
```go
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
```

- 需要认证的接口：
```go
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
```

#### 步骤 2：运行命令生成文档

有两种方式生成Swagger文档：

**方式一：使用 go run（推荐，无需安装）**
```bash
go run github.com/swaggo/swag/cmd/swag@latest init
```

**方式二：先安装 swag 工具，然后使用**
```bash
# 安装工具
go install github.com/swaggo/swag/cmd/swag@latest

# 生成文档（需要确保swag在PATH中）
swag init
```

#### 步骤 3：查看更新后的文档

启动服务后访问Swagger UI查看更新后的文档：
```
http://localhost:8080/swagger/index.html
```

### Swagger注释说明

在控制器函数上添加Swagger注释：

```go
// @Summary 接口摘要
// @Description 接口详细描述
// @Tags 标签名
// @Accept json
// @Produce json
// @Param request body models.RequestModel true "请求参数"
// @Success 200 {object} response.SuccessResponse{data=models.ResponseModel}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/endpoint [post]
```

### 认证说明

需要认证的接口需要在注释中添加：
```go
// @Security BearerAuth
```

在Swagger UI中，点击右上角的"Authorize"按钮，输入token（格式：`Bearer your_token_here` 或直接输入token）即可测试需要认证的接口。

## 后续扩展建议

- [x] 配置文件管理
- [x] 统一错误处理和响应格式
- [x] 业务错误码系统
- [x] SLS日志记录
- [x] Swagger API文档
- [ ] 连接数据库（MySQL/PostgreSQL）
- [ ] 添加Redis缓存
- [ ] 实现刷新Token机制
- [ ] 添加API限流
- [ ] 添加单元测试
- [ ] 日志系统完善（本地日志文件）
