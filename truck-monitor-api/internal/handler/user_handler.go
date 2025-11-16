package handler

import (
	"net/http"
	"time"

	"github.com/MISTRYUSER/truck-monitor-api/internal/service"
	"github.com/MISTRYUSER/truck-monitor-api/utils"
	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Username        string  `json:"username" binding:"required"`
	Password        string  `json:"password" binding:"required"`
	ConfirmPassword string  `json:"confirm_password" binding:"required"`
	Email           *string `json:"email" binding:"omitempty,email"`
	Phone           *string `json:"phone" binding:"omitempty,e164"`
}

type UserHandler struct {
	srv *service.UserService
}

func NewUserHandler(srv *service.UserService) *UserHandler {
	return &UserHandler{
		srv: srv,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	//1.gin 绑定校验 JSON
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadGateway, 3001, "参数错误", err.Error(), nil)
		return
	}
	//调用 Service 准备业务逻辑参数
	params := service.RegisterParams{
		Username:        req.Username,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
		Email:           req.Email,
		Phone:           req.Phone,
	}
	//执行 Service 执行业务逻辑
	user, err := h.srv.Register(c.Request.Context(), params)
	if err != nil {
		if err.Error() == "username already exists" {
			utils.Error(c, http.StatusConflict, 1001, "用户名已存在", err.Error(), nil)
		} else if err.Error() == "Passwords do not match" {
			utils.Error(c, http.StatusBadRequest, 3002, "密码不匹配", err.Error(), nil)
		} else {
			utils.Error(c, http.StatusInternalServerError, 9999, "服务器内部错误", err.Error(), nil)
		}
		return
	}
	//4.响应成功
	data := gin.H{
		"userId":    user.ID,
		"username":  user.Username,
		"createdAt": user.CreatedAt.Format(time.RFC3339),
	}
	utils.Success(c, http.StatusCreated, 201, "注册成功", data)
}
