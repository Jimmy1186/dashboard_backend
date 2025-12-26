package routes

import (
	"kenmec/jimmy/db"
	"kenmec/jimmy/routes/setting"

	"github.com/gin-gonic/gin"
)


func RegisterUnderApi (rg *gin.RouterGroup, q *db.Queries){

	s:= rg.Group("/setting")
	
	setting.RegisterSetting(s, q)

}