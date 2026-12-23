package controller

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func AddNewsForm(c *gin.Context) {
	c.HTML(200, "addNews.html", nil)
}
func AddNewsHandler(c *gin.Context) {
	err := c.Request.ParseForm()
	if err != nil {
		fmt.Println("error parsing form")
	}
	title := c.PostForm("title")
	description := c.PostForm("description")
	time := c.PostForm("time")
	date := c.PostForm("date")

	news := entity.News{
		Id:          17,
		Title:       title,
		Description: description,
		Time:        time,
		Date:        date,
	}

	_context := context.Background()
	errCreateRecord := gorm.G[entity.News](database.GormDB).Create(_context, &news)
	if errCreateRecord != nil {
		fmt.Println(errCreateRecord)
	}
	c.Redirect(http.StatusSeeOther, "/home")
}
