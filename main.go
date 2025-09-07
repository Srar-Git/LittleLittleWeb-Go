package main

import (
	"LittleLittleWeb/pkg/api"
	"LittleLittleWeb/pkg/api/middleware"
	handler2 "LittleLittleWeb/pkg/api/openapi/handler"
	"LittleLittleWeb/pkg/common/config"
	"LittleLittleWeb/pkg/database"
	"log"
)

func main() {
	config.InitConfig()
	database.InitDb()

	api.InitApi(
		api.ApiPrefix{OpenAPIPrefix: "openapi"},
		middleware.Authentication(),
		middleware.Cors(),
	)
	api.GetOpenApi().RegisterHandlers(
		handler2.NewArticleHandler(),
		handler2.NewUserHandler(),
		handler2.NewAuthHandler(),
	)
	// load htmls
	api.GetGlobalGin().LoadHTMLGlob("templates/*")
	if err := api.GetGlobalGin().Run(":8080"); err != nil {
		log.Fatal("启动服务器失败：", err)
	}
}
