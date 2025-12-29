package service

import (
	"context"
	"github.com/yourname/archi-gen-domain/user/domain/entity"
	"github.com/yourname/archi-gen-domain/user/domain/repository"
)

// UserDomainService 用户领域服务
// 处理跨实体的业务逻辑
type UserDomainService struct {
	userRepo repository.UserRepository
}

// NewUserDomainService 创建用户领域服务
func NewUserDomainService(userRepo repository.UserRepository) *UserDomainService {
	return &UserDomainService{
		userRepo: userRepo,
	}
}

// Register 用户注册
func (s *UserDomainService) Register(ctx context.Context, username, email, password string) (*entity.User, error) {
	// 检查用户名是否已存在
	existingUser, err := s.userRepo.FindByUsername(ctx, username)
	if err == nil && existingUser != nil {
		return nil, ErrUsernameAlreadyExists
	}

	// 检查邮箱是否已存在
	existingUser, err = s.userRepo.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// 创建用户实体（业务逻辑在实体中）
	user, err := entity.NewUser(username, email, password)
	if err != nil {
		return nil, err
	}

	// 保存用户
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// ActivateUser 激活用户
func (s *UserDomainService) ActivateUser(ctx context.Context, userID string) error {
	// 获取用户
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	// 执行激活（业务逻辑在实体中）
	if err := user.Activate(); err != nil {
		return err
	}

	// 保存更改
	return s.userRepo.Save(ctx, user)
}

// BlockUser 封禁用户
func (s *UserDomainService) BlockUser(ctx context.Context, userID string) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := user.Block(); err != nil {
		return err
	}

	return s.userRepo.Save(ctx, user)
}

// 业务错误
var (
	ErrUsernameAlreadyExists = &entity.DomainError{Message: "username already exists"}
	ErrEmailAlreadyExists    = &entity.DomainError{Message: "email already exists"}
)
