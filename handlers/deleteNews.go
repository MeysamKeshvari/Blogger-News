package handlers

import (
	"BloggerNews/database"
	"BloggerNews/entity"
	"github.com/gin-gonic/gin"
	"net/http"
)

func DeleteNewsByID() gin.HandlerFunc {

	return func(c *gin.Context) {
		id := c.Param("id")
		result := database.GormDB.Delete(&entity.News{}, id)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": result.Error.Error(),
			})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "news not found",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "news delete successfully",
		})
	}

}
