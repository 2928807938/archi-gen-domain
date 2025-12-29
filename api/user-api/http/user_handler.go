package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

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
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	resp, err := h.appService.Register(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}

// Activate 激活用户接口
// POST /api/users/activate
func (h *UserHandler) Activate(c *gin.Context) {
	var req dto.ActivateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	if err := h.appService.ActivateUser(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.SuccessWithMessage("用户激活成功", nil))
}

// Block 封禁用户接口
// POST /api/users/block
func (h *UserHandler) Block(c *gin.Context) {
	var req dto.BlockUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(400, err.Error()))
		return
	}

	if err := h.appService.BlockUser(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusOK, types.FromError(err))
		return
	}

	c.JSON(http.StatusOK, types.SuccessWithMessage("用户封禁成功", nil))
}

// RegisterRoutes 注册路由
func (h *UserHandler) RegisterRoutes(r *gin.Engine) {
	userGroup := r.Group("/api/users")
	// 使用 TraceID 中间件
	userGroup.Use(middleware.TraceID())
	{
		userGroup.POST("/register", h.Register)
		userGroup.POST("/activate", h.Activate)
		userGroup.POST("/block", h.Block)
	}
}
