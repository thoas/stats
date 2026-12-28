package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thoas/stats"
)

// Stats provides response time, status code count, etc.
var Stats = stats.New()

func main() {
	r := gin.New()

	r.Use(func(c *gin.Context) {
		beginning := time.Now()
		c.Next()
		size := 0
		if c.Writer.Written() {
			size = c.Writer.Size()
		}
		Stats.End(beginning, stats.WithStatusCode(c.Writer.Status()), stats.WithSize(size))
	})

	r.GET("/stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, Stats.Data())
	})

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"hello": "world"})
	})

	r.Run(":3001")
}
