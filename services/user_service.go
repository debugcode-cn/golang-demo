package services

import (
	"errors"
	"time"

	"golang-demo/models"

	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务接口
type UserService interface {
	Register(req *models.RegisterRequest) (*models.UserResponse, error)
	Login(req *models.LoginRequest) (*models.User, error)
	GetUserByID(id int) (*models.User, error)
	GetUserByUsername(username string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

type userService struct {
	users  []*models.User
	nextID int
}

// NewUserService 创建用户服务实例
func NewUserService() UserService {
	return &userService{
		users:  make([]*models.User, 0),
		nextID: 1,
	}
}

// Register 用户注册
func (s *userService) Register(req *models.RegisterRequest) (*models.UserResponse, error) {
	// 检查用户名是否已存在
	if _, err := s.GetUserByUsername(req.Username); err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if _, err := s.GetUserByEmail(req.Email); err == nil {
		return nil, errors.New("邮箱已被注册")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	// 创建用户
	now := time.Now()
	user := &models.User{
		ID:        s.nextID,
		Username:  req.Username,
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.users = append(s.users, user)
	s.nextID++

	// 返回用户响应（不包含密码）
	return &models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// Login 用户登录
func (s *userService) Login(req *models.LoginRequest) (*models.User, error) {
	// 查找用户
	user, err := s.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	return user, nil
}

// GetUserByID 根据ID获取用户
func (s *userService) GetUserByID(id int) (*models.User, error) {
	for _, user := range s.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.New("用户不存在")
}

// GetUserByUsername 根据用户名获取用户
func (s *userService) GetUserByUsername(username string) (*models.User, error) {
	for _, user := range s.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, errors.New("用户不存在")
}

// GetUserByEmail 根据邮箱获取用户
func (s *userService) GetUserByEmail(email string) (*models.User, error) {
	for _, user := range s.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("用户不存在")
}
