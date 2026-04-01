package router

import (
	"github.com/gin-gonic/gin"
	"github.com/swaggo/gin-swagger"
    "github.com/swaggo/files"
	"go.uber.org/zap"
	"net/http"

	"chat/pkg/log"
	"chat/pkg/common/response"
	"chat/internal/api/v1"
)

func InitRouter() *gin.Engine {
	server := gin.Default()
	server.Use(Cors())
	server.Use(Recovery)

	group := server.Group("/api/v1")
	{
		group.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		group.POST("/register", v1.Register)
		group.POST("/login",v1.Login)
		group.PUT("/user",v1.UpdateUser)

		group.GET("/socket",RunSocket)
	}
	return server
}

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")
		if origin != "" { 
			c.Header("Access-Control-Allow-Origin", "*") // 可将将 * 替换为指定的域名
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			c.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if method == "OPTIONS" {
			c.JSON(http.StatusOK, "ok!")
		}
		defer func() { 
			if err := recover(); err != nil {
				log.Logger.Error("panic recover err: %v", zap.Any("err", err))
			}
		}()

		c.Next()
	}
}

func Recovery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Logger.Error("gin catch error: ", log.Any("gin catch error: ", r))
			c.JSON(http.StatusOK, response.FailMsg("系统内部错误"))
		}
	}()
	c.Next()
}