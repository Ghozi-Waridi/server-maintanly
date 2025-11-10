package main

import (
	"go-server/config"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "server running dan terhubung ke DB (cek log)!"})
	})

	r.Run(":80")
}
