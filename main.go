package main

import (
	"BloggerNews/api"
	"BloggerNews/controller"
	"BloggerNews/database"
	"BloggerNews/entity"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func main() {
	route := gin.Default()
	route.Use(gin.Logger())
	route.Static("/static", "./static")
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
		api.AddNews(context)
	})
	route.GET("/api/v1/getAllNews", func(context *gin.Context) {
		api.GetAllNews(context)
	})
	route.DELETE("/api/v1/deleteNews/:id", api.DeleteNewsByID())
	route.POST("api/v1/signup", func(context *gin.Context) {
		api.Signup(context)
	})
	route.POST("api/v1/signIn", func(context *gin.Context) {
		api.SignIn(context)
	})

	// ------------------------UI------------------------

	route.GET("/home", func(context *gin.Context) {
		api.GetAllNewsForUI(context)
	})

	route.GET("/signup", controller.SignupForm)
	route.POST("/signupHandler", controller.Signup)

	route.GET("/signIn", controller.SignInForm)
	route.POST("/signInHandler", controller.SignInHandler)

	route.GET("/addNews", controller.AddNewsForm)
	route.POST("/addNewsHandler", controller.AddNewsHandler)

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
