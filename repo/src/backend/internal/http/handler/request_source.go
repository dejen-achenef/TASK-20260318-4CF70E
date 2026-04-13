package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func requestSource(c *gin.Context) string {
	requestID, _ := c.Get("request_id")
	return fmt.Sprintf("%s|%s|%v", c.ClientIP(), c.FullPath(), requestID)
}

