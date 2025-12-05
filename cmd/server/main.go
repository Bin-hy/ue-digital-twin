// @title UE Digital Twin API
// @version 1.0
// @description 企业级、高并发 Gin 脚手架 API
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"flag"
	"os"
	"ue-digital-twin/internal/app"
)

func main() {
	cfg := flag.String("config", "", "path to config file")
	flag.Parse()
	if *cfg != "" {
		_ = os.Setenv("CONFIG_PATH", *cfg)
	}
	app.Run()
}
