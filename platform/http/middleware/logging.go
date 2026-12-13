package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}

		log.Printf(
			"method=%s route=%s status=%d duration_us=%d",
			c.Request.Method,
			route,
			c.Writer.Status(),
			time.Since(start).Microseconds(),
		)
	}
}
