package http

import (
	"context"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/route"

	"github.com/yourname/archi-gen-domain/api/user-api/dto"
	"github.com/yourname/archi-gen-domain/api/user-api/service"
	"github.com/yourname/archi-gen-domain/share/middleware"
	"github.com/yourname/archi-gen-domain/share/types"
)

// UserHandler 用户HTTP处理器
type UserHandler struct {
	appService *service.UserAppService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(appService *service.UserAppService) *UserHandler {
	return &UserHandler{
		appService: appService,
	}
}

// Register 用户注册接口
// POST /api/users/register
func (h *UserHandler) Register(ctx context.Context, c *app.RequestContext) {
	var req dto.RegisterUserRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	resp, err := h.appService.Register(ctx, &req)
	if err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}

// Activate 激活用户接口
// POST /api/users/activate
func (h *UserHandler) Activate(ctx context.Context, c *app.RequestContext) {
	var req dto.ActivateUserRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	if err := h.appService.ActivateUser(ctx, &req); err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.SuccessWithMessage("用户激活成功", nil))
}

// Block 封禁用户接口
// POST /api/users/block
func (h *UserHandler) Block(ctx context.Context, c *app.RequestContext) {
	var req dto.BlockUserRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	if err := h.appService.BlockUser(ctx, &req); err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.SuccessWithMessage("用户封禁成功", nil))
}

// RegisterRoutes 注册路由
func (h *UserHandler) RegisterRoutes(r route.RouterGroup) {
	userGroup := r.Group("/api/users")
	// 使用 TraceID 中间件
	userGroup.Use(middleware.TraceID())
	{
		userGroup.POST("/register", h.Register)
		userGroup.POST("/activate", h.Activate)
		userGroup.POST("/block", h.Block)
	}
}
