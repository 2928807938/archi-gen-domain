package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/yourname/archi-gen-domain/share/utils"
)

const (
	// TraceIDHeader TraceID 请求头名称
	TraceIDHeader = "X-Trace-ID"
	// TraceIDKey Context 中的 TraceID 键名
	TraceIDKey = "trace_id"
)

// TraceID 追踪ID中间件
// 从请求头读取或生成新的 TraceID，并设置到响应头和 Context 中
func TraceID() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 尝试从请求头获取 TraceID
		traceID := string(c.GetHeader(TraceIDHeader))

		// 如果请求头中没有 TraceID，则生成一个新的
		if traceID == "" {
			traceID = utils.GenerateTraceID()
		}

		// 将 TraceID 设置到 Context 中
		c.Set(TraceIDKey, traceID)

		// 将 TraceID 设置到响应头中
		c.Header(TraceIDHeader, traceID)

		c.Next(ctx)
	}
}

// GetTraceID 从 RequestContext 中获取 TraceID
func GetTraceID(c *app.RequestContext) string {
	if traceID, exists := c.Get(TraceIDKey); exists {
		if id, ok := traceID.(string); ok {
			return id
		}
	}
	return ""
}
