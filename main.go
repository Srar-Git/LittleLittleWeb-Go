package main

import (
	"LittleLittleWeb/api"
	"LittleLittleWeb/api/middleware"
	"LittleLittleWeb/api/openapi/handler"
	"LittleLittleWeb/common/config"
	"LittleLittleWeb/database"
	"log"
)

func main() {
	config.InitConfig()
	database.InitDb()

	api.InitApi(
		api.ApiPrefix{OpenAPIPrefix: "openapi"},
		middleware.Authentication(),
	)
	api.GetOpenApi().RegisterHandlers(
		handler.NewArticleHandler(),
		handler.NewAuthHandler(),
	)
	//router := gin.Default()
	//
	//router.POST("/login", middleware.Login)
	//
	//router.Use(middleware.Authentication())

	if err := api.GetGlobalGin().Run(":8080"); err != nil {
		log.Fatal("启动服务器失败：", err)
	}
}
