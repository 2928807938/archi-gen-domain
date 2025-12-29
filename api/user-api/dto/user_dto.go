package dto

// RegisterUserRequest 用户注册请求
type RegisterUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// RegisterUserResponse 用户注册响应
type RegisterUserResponse struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// GetUserResponse 获取用户响应
type GetUserResponse struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// ListUsersRequest 用户列表请求
type ListUsersRequest struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"page_size" binding:"min=1,max=100"`
}

// ListUsersResponse 用户列表响应
type ListUsersResponse struct {
	Total int64              `json:"total"`
	Users []*GetUserResponse `json:"users"`
}

// ActivateUserRequest 激活用户请求
type ActivateUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// BlockUserRequest 封禁用户请求
type BlockUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Reason string `json:"reason"`
}
