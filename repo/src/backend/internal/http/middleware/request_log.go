package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		requestID, _ := c.Get("request_id")
		log.Printf("event=request method=%s path=%s status=%d latency_ms=%d request_id=%v client_ip=%s",
			c.Request.Method,
			c.FullPath(),
			c.Writer.Status(),
			time.Since(start).Milliseconds(),
			requestID,
			c.ClientIP(),
		)
		for _, e := range c.Errors {
			log.Printf("event=error request_id=%v path=%s error=%q", requestID, c.FullPath(), e.Error())
		}
	}
}
