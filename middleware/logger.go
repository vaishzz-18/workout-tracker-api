package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger logs the details of each incoming HTTP request
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		// Process request
		c.Next()

		latency := time.Since(t)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		log.Printf("[API] | %3d | %13v | %-7s %s\n",
			status,
			latency,
			method,
			path,
		)
	}
}
