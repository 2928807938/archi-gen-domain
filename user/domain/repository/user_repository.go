package repository

import (
	"context"

	"github.com/yourname/archi-gen-domain/user/domain/entity"
)

// UserRepository 用户仓储接口
// 领域层定义接口，基础设施层实现
type UserRepository interface {
	// Save 保存用户（新增或更新）
	Save(ctx context.Context, user *entity.User) error

	// FindByID 根据ID查找用户
	FindByID(ctx context.Context, id string) (*entity.User, error)

	// FindByEmail 根据邮箱查找用户
	FindByEmail(ctx context.Context, email string) (*entity.User, error)

	// FindByUsername 根据用户名查找用户
	FindByUsername(ctx context.Context, username string) (*entity.User, error)

	// Delete 删除用户
	Delete(ctx context.Context, id string) error

	// List 查询用户列表
	List(ctx context.Context, offset, limit int) ([]*entity.User, error)

	// Count 统计用户总数
	Count(ctx context.Context) (int64, error)
}
