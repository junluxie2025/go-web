package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func mw1() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("mw1 before")
		c.Next()
		fmt.Println("mw1 after")
	}
}

func mw2() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("mw2 before")
		c.Next()
		fmt.Println("mw2 after")
	}
}

func middleware() {
	r := gin.Default()

	r.Use(mw1())

	//r.POST("/user", mw1(), func(c *gin.Context) {
	//
	//})

	//r.GET("/user", mw1(), mw2(), func(c *gin.Context) {
	//	fmt.Println("self")
	//})
	//grp1 := r.Group("/v1")
	//grp1.Use(mw2())

	//身份验证
	user := r.Group("/user", gin.BasicAuth(gin.Accounts{
		"user1": "123456",
	}))
	user.GET("/name", func(c *gin.Context) {
		user := c.MustGet(gin.AuthUserKey).(string)
		c.String(http.StatusOK, user)
		//if secret, ok := secrets[user]; ok {
		//	c.JSON(http.StatusOK, gin.H{"user": user, "secret": secret})
		//} else {
		//	c.JSON(http.StatusOK, gin.H{"user": user, "secret": "NO SECRET :("})
		//}
	})

	err := r.Run(":8080")
	if err != nil {
		fmt.Println(err)
	}
}
