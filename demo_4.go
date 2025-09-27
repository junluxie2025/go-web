package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type User struct {
	UserName string `json:"u" uri:"u" form:"u"`
	Password string `json:"p" uri:"p" form:"p"`
}

type User2 struct {
	Sex    string `json:"sex"`
	Height string `json:"height"`
	Email  string `json:"email" binding:"required;email"`
}

func parameters() {
	r := gin.Default()

	//http://localhost:8080/user/111/123456
	//r.GET("/user/:u/:p", func(c *gin.Context) {
	//	user := c.Param("u")
	//	password := c.Param("p")
	//
	//	c.JSON(http.StatusOK, gin.H{
	//		"user":     user,
	//		"password": password,
	//	})
	//})

	//r.GET("/user/:u/:p", func(c *gin.Context) {
	//	user := &User{}
	//	err := c.ShouldBindUri(user)
	//	if err != nil {
	//		c.JSON(http.StatusOK, gin.H{
	//			"err": err.Error(),
	//		})
	//	} else {
	//		c.JSON(http.StatusOK, user)
	//	}
	//})

	//http://localhost:8080/user?u=1&p=2
	//r.GET("/user", func(c *gin.Context) {
	//	user := c.Query("u")
	//	password := c.Query("p")
	//
	//	c.JSON(http.StatusOK, gin.H{
	//		"user":     user,
	//		"password": password,
	//	})
	//})

	//r.GET("/user", func(c *gin.Context) {
	//	user := &User{}
	//	err := c.ShouldBind(user)
	//	if err != nil {
	//		c.JSON(http.StatusOK, gin.H{
	//			"err": err.Error(),
	//		})
	//	} else {
	//		c.JSON(http.StatusOK, user)
	//	}
	//})

	//r.POST("/user", func(c *gin.Context) {
	//	user := &User{}
	//	err := c.ShouldBind(user)
	//	if err != nil {
	//		c.JSON(http.StatusOK, gin.H{
	//			"err": err.Error(),
	//		})
	//	} else {
	//		c.JSON(http.StatusOK, user)
	//	}
	//})

	r.POST("/user", func(c *gin.Context) {
		user := &User{}
		//err := c.MustBindWith(user,binding.JSON)
		err := c.ShouldBindBodyWith(user, binding.JSON)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"err": err.Error(),
			})
		} else {
			c.JSON(http.StatusOK, user)
		}
	})

	err := r.Run(":8080")
	if err != nil {
		fmt.Println(err)
	}
}
