package types

import (
	"github.com/yourname/archi-gen-domain/share/errors"
)

// FromError 从 AppError 创建错误响应
func FromError(err error) *Response {
	if appErr, ok := err.(*errors.AppError); ok {
		return Error(appErr.Code, appErr.Message)
	}
	// 如果不是 AppError,返回通用的内部服务器错误
	return Error(500, "internal server error")
}

// FromErrorWithData 从 AppError 创建带数据的错误响应
func FromErrorWithData(err error, data interface{}) *Response {
	if appErr, ok := err.(*errors.AppError); ok {
		return ErrorWithData(appErr.Code, appErr.Message, data)
	}
	// 如果不是 AppError,返回通用的内部服务器错误
	return ErrorWithData(500, "internal server error", data)
}

// HandleError 处理错误并返回适当的响应
// 如果 err 为 nil,返回成功响应;否则返回错误响应
func HandleError(err error, successData interface{}) *Response {
	if err == nil {
		return Success(successData)
	}
	return FromError(err)
}

// HandlePageError 处理分页查询错误并返回适当的响应
// 如果 err 为 nil,返回分页成功响应;否则返回错误响应
func HandlePageError(err error, data interface{}, pageInfo *PageInfo) interface{} {
	if err == nil {
		return PageSuccess(data, pageInfo)
	}
	return FromError(err)
}
