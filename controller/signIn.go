package controller

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"errors"
	"github.com/gorilla/sessions"
	"gorm.io/gorm"
	"net/http"

	"fmt"
	"github.com/gin-gonic/gin"
)

var Store = sessions.NewCookieStore([]byte("admin"))
var P interface{}

func SignInForm(c *gin.Context) {
	c.Writer.Header().Set("Cache-Control", "no-cache, no-store,must-revalidate")
	c.Writer.Header().Set("Pragma", "no-cache")
	c.Writer.Header().Set("Expires", "0")
	c.HTML(http.StatusOK, "signIn.html", nil)
}
func SignInHandler(c *gin.Context) {
	c.Writer.Header().Set("Cache-Control", "no-cache,no-store ,must-revalidate")
	err := c.Request.ParseForm()
	if err != nil {
		fmt.Println("error parsing form")
	}
	Username := c.PostForm("username")
	Password := c.PostForm("password")
	var user entity.User
	//var status bool

	var userId int
	err = database.GormDB.Table("tbluser").Select("user_id", userId).Where("'userName' = ? AND password = ?", Username, Password).Find(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Println("wrong username and password...")
			c.Redirect(301, "/signIn")
		} else {
			//status = true
			fmt.Println("user_id:", userId)
			fmt.Println("username and password:", user.UserName, user.Password)
		}
	}
	session, err := Store.Get(c.Request, "session")
	session.Values["username"] = Username
	P = session.Values["username"]
	session.Save(c.Request, c.Writer)
	c.Redirect(301, "/home")
}
