package main

import (
	"LittleLittleWeb/api/middleware"
	"LittleLittleWeb/common/config"
	"LittleLittleWeb/database"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {
	config.InitConfig()
	db := database.InitDB()

	// 创建 Gin 路由引擎
	router := gin.Default()

	// 1. 创建文章 - POST /articles
	router.POST("/articles", func(c *gin.Context) {
		var article database.Article
		// 将请求 JSON 数据绑定到 article 结构体中
		if err := c.ShouldBindJSON(&article); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		// 插入数据库
		if err := db.Create(&article).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, article)
	})

	router.POST("/login", middleware.Login)

	// 2. 获取所有文章 - GET /articles
	router.GET("/articles", func(c *gin.Context) {
		var articles []database.Article
		if err := db.Find(&articles).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, articles)
	})

	// 3. 修改文章 - PUT /articles/:id
	router.PUT("/articles/:id", func(c *gin.Context) {
		var article database.Article
		id := c.Param("id")
		// 先查找该文章是否存在
		if err := db.First(&article, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "Article not found"})
			return
		}
		var updatedData database.Article
		if err := c.ShouldBindJSON(&updatedData); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		// 更新字段
		article.Title = updatedData.Title
		article.Subtitle = updatedData.Subtitle
		article.Body = updatedData.Body
		article.Summary = updatedData.Summary

		if err := db.Save(&article).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, article)
	})

	// 4. 删除文章 - DELETE /articles/:id
	router.DELETE("/articles/:id", func(c *gin.Context) {
		id := c.Param("id")
		// 可选：先检查文章是否存在
		var article database.Article
		if err := db.First(&article, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "Article not found"})
			return
		}
		if err := db.Delete(&database.Article{}, id).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Article deleted successfully"})
	})

	router.Use(middleware.Authentication())

	// 启动服务，监听 8080 端口
	if err := router.Run(":8080"); err != nil {
		log.Fatal("启动服务器失败：", err)
	}
}
