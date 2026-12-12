package api

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func Signup(contextGin *gin.Context) {
	user := entity.User{}
	data, err := contextGin.GetRawData()
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "User is not defined")
		return
	}
	err = json.Unmarshal(data, &user)
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "Bad Input")
		return
	}
	_context := context.Background()
	errCreateRecord := gorm.G[entity.User](database.GormDB).Create(_context, &user)
	if errCreateRecord != nil {
		fmt.Println(errCreateRecord)
		contextGin.AbortWithStatusJSON(400, "Couldn't create new User")
	} else {
		contextGin.JSON(http.StatusOK, "User is successfully Created")
	}
}

func SignIn(contextGin *gin.Context) {
	user := entity.User{}
	data, err := contextGin.GetRawData()
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "User is not defined")
		return
	}
	err = json.Unmarshal(data, &user)
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "Bad Input")
		return
	}
}
