package entity

import "time"

// UserPO 用户持久化对象（数据库实体）
// PO: Persistent Object
type UserPO struct {
	ID        string     `gorm:"primaryKey;column:id"`
	Username  string     `gorm:"column:username;uniqueIndex;not null"`
	Email     string     `gorm:"column:email;uniqueIndex;not null"`
	Password  string     `gorm:"column:password;not null"`
	Status    int        `gorm:"column:status;default:0"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at;index"`
}

// TableName 指定表名
func (UserPO) TableName() string {
	return "users"
}
