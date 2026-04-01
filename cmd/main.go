package main

import (
	"chat/config"
	"chat/pkg/log"
	"chat/pkg/pool"
	"chat/internal/router"
	"chat/internal/server"

	"net/http"
	"time"
)
// @title           Chat Room API
// @version         1.0
// @description     这是一个聊天室项目的后端接口文档
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	log.InitLogger(config.GetConfig().Log.Path,config.GetConfig().Log.Level)
	// 打印配置信息(利用反射打印结构体信息)
	log.Logger.Info("config", log.Any("config", config.GetConfig()))

	pool.InitDB()
	log.Logger.Info("init db", log.String("init db", "init db success"))
	log.Logger.Info("start server", log.String("start", "start web sever..."))

	newRouter := router.InitRouter()

	server.MyServer = server.InitServer()
	log.Logger.Info("init server", log.String("init server", "init server success"))
	// go server.MyServer
	s := &http.Server{ 
		Addr:    ":8080",
		Handler: newRouter,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	err := s.ListenAndServe()
	if err != nil {
		log.Logger.Error("listen and serve err: ", log.Any("listen and serve err: ", err))
	}

}