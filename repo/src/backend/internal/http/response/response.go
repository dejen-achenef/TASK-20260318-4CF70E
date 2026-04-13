package response

import "github.com/gin-gonic/gin"

type APIResponse struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	RequestID string      `json:"request_id"`
}

func JSON(c *gin.Context, status int, code, message string, data interface{}) {
	requestID, _ := c.Get("request_id")
	requestIDText, ok := requestID.(string)
	if !ok {
		requestIDText = ""
	}
	c.JSON(status, APIResponse{
		Code:      code,
		Message:   message,
		Data:      data,
		RequestID: requestIDText,
	})
}
