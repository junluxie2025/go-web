package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func output() {

	r := gin.Default()

	//r.GET("/user", func(c *gin.Context) {
	//	//c.String(200, "Hello World")
	//
	//	//user := &User{
	//	//	UserName: "1111",
	//	//	Password: "123456",
	//	//}
	//	//c.JSON(200, user)
	//
	//	c.JSON(200, gin.H{
	//		"message": "Hello World",
	//		"code":    200,
	//	})
	//})

	r.LoadHTMLGlob("templates/**/*")
	r.GET("/top", func(c *gin.Context) {
		c.HTML(http.StatusOK, "top/user.impl", gin.H{
			"title": "html 测试",
		})
	})

	r.GET("/user1", func(c *gin.Context) {
		c.HTML(http.StatusOK, "sub1/a.impl", gin.H{
			"title": "html 测试",
		})
	})

	r.Run(":8080")
}
