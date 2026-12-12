package handlers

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

func AddNews(contextGin *gin.Context) {
	news := entity.News{}

	data, err := contextGin.GetRawData()
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "News is not defined")
		return
	}

	err = json.Unmarshal(data, &news)
	if err != nil {
		contextGin.AbortWithStatusJSON(400, "Bad Input")
		return
	}

	_context := context.Background()
	errCreateRecord := gorm.G[entity.News](database.GormDB).Create(_context, &news)

	if errCreateRecord != nil {
		fmt.Println(errCreateRecord)
		contextGin.AbortWithStatusJSON(400, "Couldn't create the new news.")
	} else {
		contextGin.JSON(http.StatusOK, "News is successfully created.")
	}
}
