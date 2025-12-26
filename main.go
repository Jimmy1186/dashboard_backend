package main

import (
	"database/sql"
	"kenmec/jimmy/db"
	"kenmec/jimmy/routes"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)


func main(){
  
	dsn := "root:kenmec123@tcp(127.0.0.1:3306)/corning?parseTime=true"
	conn, err := sql.Open("mysql", dsn)

	if err != nil {
		log.Fatal("資料庫連線失敗:", err)
	}

	q := db.New(conn)

	// 建立預設中介軟體 (logger, recovery) 的 Gin 路由器
  r := gin.Default()

  // 定義基本 GET 路由
  
 
  apiRoute := r.Group("/api")
  
  routes.RegisterUnderApi(apiRoute, q)
 


  r.Run()
}