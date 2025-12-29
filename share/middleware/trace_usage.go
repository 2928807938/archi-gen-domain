package middleware

/*
TraceID 中间件使用说明

## 功能说明
TraceID 中间件用于为每个 HTTP 请求分配唯一的追踪 ID，便于：
- 分布式系统中的请求链路追踪
- 日志关联和问题排查
- 性能分析和监控

## 工作原理
1. 从请求头 `X-Trace-ID` 中读取现有的 TraceID
2. 如果不存在，则自动生成新的 TraceID（格式：{timestamp}-{random_hex}）
3. 将 TraceID 设置到响应头 `X-Trace-ID` 中
4. 将 TraceID 存储到 Hertz RequestContext 中，供后续处理器使用

## 使用方式

### 1. 在路由组中使用（推荐）
func RegisterRoutes(h *server.Hertz) {
    userGroup := h.Group("/api/users")
    userGroup.Use(middleware.TraceID())
    {
        userGroup.POST("/register", handler.Register)
        userGroup.POST("/login", handler.Login)
    }
}

### 2. 在全局路由中使用
func main() {
    h := server.Default()
    h.Use(middleware.TraceID())
    // ... 注册路由
}

### 3. 在特定路由中使用
h.POST("/api/users/register", middleware.TraceID(), handler.Register)

## 在处理器中获取 TraceID

### 方法1：使用辅助函数（推荐）
func (h *Handler) SomeHandler(ctx context.Context, c *app.RequestContext) {
    traceID := middleware.GetTraceID(c)
    // 使用 traceID 记录日志等
    log.Printf("[%s] Processing request...", traceID)
}

### 方法2：直接从 RequestContext 获取
func (h *Handler) SomeHandler(ctx context.Context, c *app.RequestContext) {
    if traceID, exists := c.Get(middleware.TraceIDKey); exists {
        id := traceID.(string)
        // 使用 id
    }
}

### 方法3：从响应头获取
func (h *Handler) SomeHandler(ctx context.Context, c *app.RequestContext) {
    traceID := string(c.Response.Header.Peek(middleware.TraceIDHeader))
    // 使用 traceID
}

## 在日志中使用 TraceID

### 集成到日志系统
type Logger struct {
    c *app.RequestContext
}

func (l *Logger) Info(msg string, args ...interface{}) {
    traceID := middleware.GetTraceID(l.c)
    log.Printf("[INFO][%s] %s", traceID, fmt.Sprintf(msg, args...))
}

### 在处理器中使用
func (h *Handler) CreateUser(ctx context.Context, c *app.RequestContext) {
    logger := &Logger{c: c}
    logger.Info("Creating user...")

    // 业务逻辑
    user, err := h.service.CreateUser(...)
    if err != nil {
        logger.Error("Failed to create user: %v", err)
        return
    }

    logger.Info("User created successfully: %s", user.ID)
}

## 客户端使用

### 发送请求时携带 TraceID
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -H "X-Trace-ID: custom-trace-id-123" \
  -d '{"username":"test","password":"123456"}'

### 从响应中获取 TraceID
HTTP/1.1 200 OK
Content-Type: application/json
X-Trace-ID: 1703856000-a1b2c3d4e5f6

{
  "code": 200,
  "message": "success",
  "data": {...}
}

## TraceID 格式说明

### 标准格式（默认）
格式: {timestamp}-{random_hex}
示例: 1703856000-a1b2c3d4e5f6
说明: 13位毫秒时间戳 + 12位随机十六进制字符

### 短格式
格式: {random_hex}
示例: a1b2c3d4e5f67890
说明: 16位随机十六进制字符

## 分布式追踪最佳实践

### 1. 服务间传递 TraceID
当服务 A 调用服务 B 时，应将 TraceID 传递下去：

// 服务 A (使用 Kitex RPC)
func callServiceB(ctx context.Context, c *app.RequestContext) {
    traceID := middleware.GetTraceID(c)

    // 通过 Kitex 调用时，将 TraceID 放入 context
    ctx = metainfo.WithPersistentValue(ctx, middleware.TraceIDKey, traceID)
    resp, err := serviceBClient.SomeMethod(ctx, req)
    // ...
}

// 服务 A (使用 HTTP)
func callServiceB(ctx context.Context, c *app.RequestContext) {
    traceID := middleware.GetTraceID(c)

    req, _ := http.NewRequest("POST", "http://service-b/api/endpoint", body)
    req.Header.Set(middleware.TraceIDHeader, traceID)

    resp, err := http.DefaultClient.Do(req)
    // ...
}

### 2. 在数据库操作中使用
func (r *Repository) CreateUser(ctx context.Context, user *User) error {
    // 从 context 中获取 TraceID 并记录
    traceID := ctx.Value("trace_id").(string)
    log.Printf("[%s] Executing SQL: INSERT INTO users...", traceID)
    // ...
}

### 3. 在错误处理中使用
func (h *Handler) CreateUser(ctx context.Context, c *app.RequestContext) {
    traceID := middleware.GetTraceID(c)

    user, err := h.service.CreateUser(...)
    if err != nil {
        // 在错误响应中建议包含 TraceID 用于问题排查
        c.JSON(200, types.ErrorWithData(500, "创建失败", map[string]string{
            "trace_id": traceID,
            "error": err.Error(),
        }))
        return
    }
}

## 注意事项

1. TraceID 中间件应该尽早在中间件链中使用，确保所有后续处理都能获取到 TraceID
2. 在生产环境中，建议结合日志系统（如 ELK、Loki）统一收集和查询
3. TraceID 不应包含敏感信息
4. 建议在 API 文档中说明 TraceID 的用途和格式
5. 如果使用分布式追踪系统（如 Jaeger、Zipkin），可以将 TraceID 集成到这些系统中
6. 使用 Kitex 进行 RPC 调用时，可通过 metainfo 包传递 TraceID
*/
