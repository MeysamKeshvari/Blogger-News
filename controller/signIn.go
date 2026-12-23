package controller

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"github.com/gorilla/sessions"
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
func  SignInHandler(c *gin.Context) {
	c.Writer.Header().Set("Cache-Control", "no-cache,no-store ,must-revalidate")
	err := c.Request.ParseForm()
	if err != nil {
		fmt.Println("error parsing form")
	}
	Username := c.PostForm("username")
	Password := c.PostForm("password")
	var user entity.User
	//var status bool

	err = database.GormDB.Raw("select * from tbluser where username = ? AND password = ?", Username, Password).Find(&user).Error

	if user.Username == Username && user.Password == Password {
		//status = true
	}

	if err != nil {
		panic(err)
	} else {
		fmt.Println("firstName: ", user.FirstName)
		fmt.Println("user_id: ", user.Id)
	}

	session, err := Store.Get(c.Request, "session")
	session.Values["username"] = Username
	P = session.Values["username"]
	session.Save(c.Request, c.Writer)
	c.Redirect(301, "/home")
}
