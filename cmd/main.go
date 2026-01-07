package main

import (
	"log"

	"github.com/Bin-hy/ue-server/internal/conf"
	"github.com/Bin-hy/ue-server/internal/data"
	"github.com/Bin-hy/ue-server/internal/interfaces"
	"github.com/Bin-hy/ue-server/internal/service"
	"github.com/spf13/viper"
)

func main() {
	// 读取配置
	viper.SetConfigName("config")
	viper.AddConfigPath("./configs")
	viper.SetConfigType("yml")
	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}
	var c conf.Config
	if err := viper.Unmarshal(&c); err != nil {
		panic(err)
	}
	// 初始化日志

	// 初始化数据库
	data.NewDB(&c.Data.Database)
	// 初始化Redis
	data.NewRedis(&c.Data.Redis)
	// 运行gin服务

	// Initialize Repos
	userRepo := data.NewUserRepo()
	positionRepo := data.NewPositionRepo()
	userExtraRepo := data.NewUserExtraRepo()

	// Initialize Service
	svc := service.NewService(userRepo, positionRepo, userExtraRepo)

	router := interfaces.NewRouter(svc)
	if err := router.Run(c.Server.Http.Addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
