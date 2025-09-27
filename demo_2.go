package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func redirect() {
	r := gin.Default()

	r.GET("/user", func(c *gin.Context) {})
	//r.POST("/user", func(c *gin.Context) {})
	//r.PATCH("/user", func(c *gin.Context) {})
	//r.DELETE("/user", func(c *gin.Context) {})
	//r.POST("/user", func(c *gin.Context) {})

	r.GET("/member", func(c *gin.Context) {

		//c.Redirect(http.StatusMovedPermanently, "/user")
		c.Redirect(http.StatusMovedPermanently, "http://www.baidu.com/")
	})

	r.Static("/static", "./static")
	//r.Static("/static", "./static")
	//r.StaticFS("/static",http.Dir("static"))
	r.StaticFile("/f1", "./static/1.txt")
	// 监听并在 0.0.0.0:8080 上启动服务
	r.Run(":8080")
}
