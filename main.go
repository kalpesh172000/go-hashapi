package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	f, _ := os.Create("gin.log")
	gin.DefaultWriter = io.MultiWriter(f, os.Stdout) // log to file + console

	r := gin.New()

	// connect DB
	DB = GetConnection()

	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
        // custom log format
        return fmt.Sprintf("[%s] %s | %3d | %13v | %15s |%-7s\n",
            param.TimeStamp.Format(time.RFC3339),
            param.ClientIP,
            param.StatusCode,
            param.Latency,
            param.Method,
            param.Path,
        )
    }))
	r.Use(gin.Recovery())
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	
	r.POST("/create", createUser)
	r.POST("/login", login)

	r.Run(":8037")
}
