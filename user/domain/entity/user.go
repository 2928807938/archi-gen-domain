package entity

import (
	"time"
)

// User 用户领域实体
// 包含核心业务逻辑和行为
type User struct {
	ID        string
	Username  string
	Email     string
	Password  string // 已加密
	Status    UserStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserStatus 用户状态
type UserStatus int

const (
	UserStatusInactive UserStatus = iota // 未激活
	UserStatusActive                     // 激活
	UserStatusBlocked                    // 被封禁
)

// NewUser 创建新用户（工厂方法）
func NewUser(username, email, password string) (*User, error) {
	// 业务规则验证
	if username == "" {
		return nil, ErrUsernameRequired
	}
	if email == "" {
		return nil, ErrEmailRequired
	}

	return &User{
		Username:  username,
		Email:     email,
		Password:  password,
		Status:    UserStatusInactive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// Activate 激活用户
func (u *User) Activate() error {
	if u.Status == UserStatusActive {
		return ErrUserAlreadyActivated
	}

	u.Status = UserStatusActive
	u.UpdatedAt = time.Now()
	return nil
}

// Block 封禁用户
func (u *User) Block() error {
	if u.Status == UserStatusBlocked {
		return ErrUserAlreadyBlocked
	}

	u.Status = UserStatusBlocked
	u.UpdatedAt = time.Now()
	return nil
}

// IsActive 判断用户是否激活
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// 业务错误定义
var (
	ErrUsernameRequired     = NewDomainError("username is required")
	ErrEmailRequired        = NewDomainError("email is required")
	ErrUserAlreadyActivated = NewDomainError("user already activated")
	ErrUserAlreadyBlocked   = NewDomainError("user already blocked")
)

// DomainError 领域错误
type DomainError struct {
	Message string
}

func NewDomainError(msg string) *DomainError {
	return &DomainError{Message: msg}
}

func (e *DomainError) Error() string {
	return e.Message
}
