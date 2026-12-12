package main

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"BloggerNews/handlers"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func main() {
	route := gin.Default()
	route.Use(gin.Logger())
	route.LoadHTMLGlob("templates/*")

	database.ConnectDatabase()

	ctx := context.Background()
	news := entity.News{}
	news, err := gorm.G[entity.News](database.GormDB).Last(ctx)
	if err != nil {
		panic(err)
	} else {
		fmt.Println(news.Id)
	}

	route.GET("/api/v1/ping", func(context *gin.Context) {
		pingPong(context)
	})

	route.POST("/api/v1/addNews", func(context *gin.Context) {
		handlers.AddNews(context)
	})

	route.GET("/api/v1/getAllNews", func(context *gin.Context) {
		handlers.GetAllNews(context)
	})

	route.DELETE("/api/v1/deleteNews/:id", handlers.DeleteNewsByID())

	route.POST("api/v1/signup", func(context *gin.Context) {
		handlers.SignUp(context)
	})
	route.POST("api/v1/signIn", func(context *gin.Context) {
		handlers.SignIn(context)
	})

	route.GET("/home", func(context *gin.Context) {
		handlers.GetAllNewsForUI(context)
	})

	errPort := route.Run(":8080")
	if errPort != nil {
		panic(errPort)
	}
}

func pingPong(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}
