package server

import (
	"github.com/gin-gonic/gin"

	"github.com/MISTRYUSER/truck-monitor-api/internal/data"
	"github.com/MISTRYUSER/truck-monitor-api/internal/handler"
	"github.com/MISTRYUSER/truck-monitor-api/internal/service"
)

type Server struct {
	router      *gin.Engine
	d           *data.Data
	userHandler *handler.UserHandler
}

func NewServer(d *data.Data) *Server {
	//初始化 Gin 引擎
	//gin.Default 是 Gin 的默认配置，包括了 Logger 和 Recovery 中间件
	router := gin.Default()

	// 创建依赖链：Data → UserRepo → UserService → UserHandler
	userRepo := data.NewUserRepo(d)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	s := &Server{
		router:      router,
		d:        d,
		userHandler: userHandler,
	}
	//注册路由
	s.registerRoutes()

	return s
}

// registerRoutes 注册所有 API 路由
func (s *Server) registerRoutes() {
	// [新] 创建 '/api/v1' 根组
	apiV1 := s.router.Group("/api/v1")

	authGroup := apiV1.Group("/auth")
	{
		//POST /api/v1/auth/register
		authGroup.POST("/register", s.userHandler.Register)

	}

	// [旧] ping 路由 (我们可以保留或删除)
	apiV1.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
}

// Run 启动服务器
func (s *Server) Run(addr string) error {
	// s.router.Run() 是 Gin 的启动方法
	return s.router.Run(addr)
}
