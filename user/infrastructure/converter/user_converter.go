package converter

import (
	domainEntity "github.com/yourname/archi-gen-domain/user/domain/entity"
	infraEntity "github.com/yourname/archi-gen-domain/user/infrastructure/entity"
)

// UserConverter 用户转换器
// 负责在领域模型和持久化模型之间转换
type UserConverter struct{}

// NewUserConverter 创建用户转换器
func NewUserConverter() *UserConverter {
	return &UserConverter{}
}

// ToEntity 将持久化对象转换为领域实体
func (c *UserConverter) ToEntity(po *infraEntity.UserPO) *domainEntity.User {
	if po == nil {
		return nil
	}

	return &domainEntity.User{
		ID:        po.ID,
		Username:  po.Username,
		Email:     po.Email,
		Password:  po.Password,
		Status:    domainEntity.UserStatus(po.Status),
		CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt,
	}
}

// ToPO 将领域实体转换为持久化对象
func (c *UserConverter) ToPO(entity *domainEntity.User) *infraEntity.UserPO {
	if entity == nil {
		return nil
	}

	return &infraEntity.UserPO{
		ID:        entity.ID,
		Username:  entity.Username,
		Email:     entity.Email,
		Password:  entity.Password,
		Status:    int(entity.Status),
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

// ToEntityList 批量转换为领域实体
func (c *UserConverter) ToEntityList(pos []*infraEntity.UserPO) []*domainEntity.User {
	if len(pos) == 0 {
		return nil
	}

	entities := make([]*domainEntity.User, 0, len(pos))
	for _, po := range pos {
		entities = append(entities, c.ToEntity(po))
	}
	return entities
}
