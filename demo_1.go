package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func router() {
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "hello world")
	})

	router.Any("/login", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello world")
	})

	grp1 := router.Group("/v1")
	{
		grp1.GET("/user", func(c *gin.Context) {
			c.String(http.StatusOK, "v1 hello world")
		})
	}

	grp2 := router.Group("/v2")
	{
		grp2.GET("/user", func(c *gin.Context) {
			c.String(http.StatusOK, "v2 hello world")
		})
	}

	err := router.Run(":8080")
	if err != nil {
		fmt.Println(err)
	}
}
