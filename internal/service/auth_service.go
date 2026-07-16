package service

import (
	"errors"

	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"
	"bakery-backend/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

// AuthService 认证相关业务：登录、注册、签发令牌。
type AuthService struct {
	users  *repository.UserRepo
	secret string
	expire int // 小时
}

func NewAuthService(users *repository.UserRepo, secret string, expire int) *AuthService {
	return &AuthService{users: users, secret: secret, expire: expire}
}

// LoginResult 登录成功返回的结构。
type LoginResult struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

// Login 校验用户名密码，成功则签发 JWT。
// 安全要点：用恒定时间比较（bcrypt.CompareHashAndPassword 本身就是）；
// 用户不存在与密码错误返回同一提示，避免账号枚举。
func (s *AuthService) Login(username, password string) (*LoginResult, error) {
	u, err := s.users.FindByUsername(username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}
	if u.Status != 1 {
		return nil, errors.New("账号已被禁用，请联系管理员")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return nil, errors.New("用户名或密码错误")
	}
	token, err := jwt.Generate(s.secret, u.ID, u.Role, s.expire)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, User: u}, nil
}

// Register 创建新用户。密码以 bcrypt 哈希存储，永不存明文。
func (s *AuthService) Register(username, name, password, role string) (*models.User, error) {
	if _, err := s.users.FindByUsername(username); err == nil {
		return nil, errors.New("用户名已存在")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = "staff"
	}
	u := &models.User{
		Username: username,
		Name:     name,
		Password: string(hash),
		Role:     role,
		Status:   1,
	}
	if err := s.users.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}
