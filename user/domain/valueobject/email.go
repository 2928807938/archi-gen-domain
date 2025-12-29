package valueobject

import (
	"fmt"
	"regexp"
)

// Email 邮箱值对象
// 值对象是不可变的，包含验证逻辑
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// NewEmail 创建邮箱值对象
func NewEmail(email string) (*Email, error) {
	if email == "" {
		return nil, fmt.Errorf("email cannot be empty")
	}

	if !emailRegex.MatchString(email) {
		return nil, fmt.Errorf("invalid email format: %s", email)
	}

	return &Email{value: email}, nil
}

// Value 获取邮箱值
func (e *Email) Value() string {
	return e.value
}

// String 实现Stringer接口
func (e *Email) String() string {
	return e.value
}

// Equals 比较两个邮箱是否相等
func (e *Email) Equals(other *Email) bool {
	if other == nil {
		return false
	}
	return e.value == other.value
}

// Domain 获取邮箱域名
func (e *Email) Domain() string {
	for i := len(e.value) - 1; i >= 0; i-- {
		if e.value[i] == '@' {
			return e.value[i+1:]
		}
	}
	return ""
}
