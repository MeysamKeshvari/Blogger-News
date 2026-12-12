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

func SignupForm(c *gin.Context) {
	c.HTML(200, "signup.html", nil)
}

func Signup(c *gin.Context) {

	err := c.Request.ParseForm()
	if err != nil {
		fmt.Println("error parsing form")
	}
	firstName := c.PostForm("firstName")
	lastName := c.PostForm("lastName")
	username := c.PostForm("username")
	password := c.PostForm("password")

	user := entity.User{
		Id:        1006,
		FirstName: firstName,
		LastName:  lastName,
		UserName:  username,
		Password:  password,
	}
	_context := context.Background()
	errCreateRecord := gorm.G[entity.User](database.GormDB).Create(_context, &user)
	if errCreateRecord != nil {
		fmt.Println(errCreateRecord)
	}
	c.Redirect(http.StatusSeeOther, "/signIn")
}
