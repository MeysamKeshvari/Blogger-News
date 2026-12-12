package handlers

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetAllNews(contextGin *gin.Context) {
	var newsArray []entity.News
	result := database.GormDB.Find(&newsArray)
	count := result.RowsAffected
	fmt.Println("Count... ", count)

	contextGin.IndentedJSON(http.StatusOK, newsArray)

	m, err := json.Marshal(newsArray)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(m))
}
func GetAllNewsForUI(context_ *gin.Context) {
	data := fetchAllNews()
	context_.HTML(http.StatusOK, "home.html", gin.H{
		"title": "Blogger News..",
		"news":  data,
	})
}

func fetchAllNews() []entity.News {
	var news []entity.News
	result := database.GormDB.Find(&news)
	fmt.Println("result... ", &result)
	for range news {
		var n entity.News
		news = append(news, n)
	}
	return news
}
