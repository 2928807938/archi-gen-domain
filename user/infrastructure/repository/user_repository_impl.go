package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	domainEntity "github.com/yourname/archi-gen-domain/user/domain/entity"
	domainRepo "github.com/yourname/archi-gen-domain/user/domain/repository"
	"github.com/yourname/archi-gen-domain/user/infrastructure/converter"
	infraEntity "github.com/yourname/archi-gen-domain/user/infrastructure/entity"
)

// UserRepositoryImpl 用户仓储实现
// 实现领域层定义的UserRepository接口
type UserRepositoryImpl struct {
	db        *gorm.DB
	converter *converter.UserConverter
}

// NewUserRepository 创建用户仓储实例
func NewUserRepository(db *gorm.DB) domainRepo.UserRepository {
	return &UserRepositoryImpl{
		db:        db,
		converter: converter.NewUserConverter(),
	}
}

// Save 保存用户
func (r *UserRepositoryImpl) Save(ctx context.Context, user *domainEntity.User) error {
	po := r.converter.ToPO(user)

	// 如果ID为空，生成新ID
	if po.ID == "" {
		// TODO: 生成唯一ID（例如使用UUID）
		// po.ID = uuid.New().String()
	}

	return r.db.WithContext(ctx).Save(po).Error
}

// FindByID 根据ID查找用户
func (r *UserRepositoryImpl) FindByID(ctx context.Context, id string) (*domainEntity.User, error) {
	var po infraEntity.UserPO
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return r.converter.ToEntity(&po), nil
}

// FindByEmail 根据邮箱查找用户
func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, email string) (*domainEntity.User, error) {
	var po infraEntity.UserPO
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return r.converter.ToEntity(&po), nil
}

// FindByUsername 根据用户名查找用户
func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, username string) (*domainEntity.User, error) {
	var po infraEntity.UserPO
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return r.converter.ToEntity(&po), nil
}

// Delete 删除用户
func (r *UserRepositoryImpl) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&infraEntity.UserPO{}, "id = ?", id).Error
}

// List 查询用户列表
func (r *UserRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*domainEntity.User, error) {
	var pos []*infraEntity.UserPO
	err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&pos).Error
	if err != nil {
		return nil, err
	}

	return r.converter.ToEntityList(pos), nil
}

// Count 统计用户总数
func (r *UserRepositoryImpl) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&infraEntity.UserPO{}).Count(&count).Error
	return count, err
}

var (
	ErrUserNotFound = errors.New("user not found")
)
