package middleware

import (
	"log"
	"net/http"

	"workout-tracker/utils"

	"github.com/gin-gonic/gin"
)

// GlobalErrorHandler catches panics and returns a structured JSON error
func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[Panic Recovered] %s", err)
				utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}
