package routes

import (
	"kenmec/jimmy/db"
	"net/http"

	"github.com/gin-gonic/gin"
)



func RegisterSetting(rg *gin.RouterGroup, q *db.Queries){

	setting:= rg.Group("/setting")
	{
		setting.GET("/all-loc", func(ctx *gin.Context) {
			data, err := q.AllTitleBridgeLoc(ctx)

			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{
					"error":"no data" +err.Error(),
				})
				return
			}

			ctx.JSON(http.StatusOK, gin.H{
				"status":"success",
				"data": data,
			})

		})
	}


}