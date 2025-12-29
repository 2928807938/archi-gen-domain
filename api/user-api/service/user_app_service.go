package service

import (
	"context"

	"github.com/yourname/archi-gen-domain/api/user-api/dto"
	domainService "github.com/yourname/archi-gen-domain/user/domain/service"
)

// UserAppService 用户应用服务
// 协调领域服务，处理DTO转换
type UserAppService struct {
	domainService *domainService.UserDomainService
}

// NewUserAppService 创建用户应用服务
func NewUserAppService(domainService *domainService.UserDomainService) *UserAppService {
	return &UserAppService{
		domainService: domainService,
	}
}

// Register 用户注册
func (s *UserAppService) Register(ctx context.Context, req *dto.RegisterUserRequest) (*dto.RegisterUserResponse, error) {
	// 调用领域服务
	user, err := s.domainService.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	// 转换为响应DTO
	return &dto.RegisterUserResponse{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}

// ActivateUser 激活用户
func (s *UserAppService) ActivateUser(ctx context.Context, req *dto.ActivateUserRequest) error {
	return s.domainService.ActivateUser(ctx, req.UserID)
}

// BlockUser 封禁用户
func (s *UserAppService) BlockUser(ctx context.Context, req *dto.BlockUserRequest) error {
	return s.domainService.BlockUser(ctx, req.UserID)
}
