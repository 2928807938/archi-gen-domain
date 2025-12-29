package types

// Response 统一 API 响应结构
type Response struct {
	Code    int         `json:"code"`           // 状态码
	Message string      `json:"message"`        // 响应消息
	Data    interface{} `json:"data,omitempty"` // 响应数据
}

// PageInfo 分页信息
type PageInfo struct {
	Page     int   `json:"page"`      // 当前页码
	PageSize int   `json:"page_size"` // 每页大小
	Total    int64 `json:"total"`     // 总记录数
	Pages    int   `json:"pages"`     // 总页数
}

// PageResponse 分页响应结构
type PageResponse struct {
	Code     int         `json:"code"`                // 状态码
	Message  string      `json:"message"`             // 响应消息
	Data     interface{} `json:"data,omitempty"`      // 响应数据列表
	PageInfo *PageInfo   `json:"page_info,omitempty"` // 分页信息
}

// Success 创建成功响应
func Success(data interface{}) *Response {
	return &Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// SuccessWithMessage 创建带自定义消息的成功响应
func SuccessWithMessage(message string, data interface{}) *Response {
	return &Response{
		Code:    200,
		Message: message,
		Data:    data,
	}
}

// Error 创建错误响应
func Error(code int, message string) *Response {
	return &Response{
		Code:    code,
		Message: message,
	}
}

// ErrorWithData 创建带数据的错误响应
func ErrorWithData(code int, message string, data interface{}) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// PageSuccess 创建分页成功响应
func PageSuccess(data interface{}, pageInfo *PageInfo) *PageResponse {
	return &PageResponse{
		Code:     200,
		Message:  "success",
		Data:     data,
		PageInfo: pageInfo,
	}
}

// PageSuccessWithMessage 创建带自定义消息的分页成功响应
func PageSuccessWithMessage(message string, data interface{}, pageInfo *PageInfo) *PageResponse {
	return &PageResponse{
		Code:     200,
		Message:  message,
		Data:     data,
		PageInfo: pageInfo,
	}
}

// NewPageInfo 创建分页信息
func NewPageInfo(page, pageSize int, total int64) *PageInfo {
	pages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		pages++
	}
	return &PageInfo{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Pages:    pages,
	}
}
