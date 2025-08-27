package middleware

import "github.com/gin-gonic/gin"

type SuccessResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Errors  interface{} `json:"errors,omitempty"`
}

func CommonSuccessResponse(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, SuccessResponse{Status: status, Message: message, Data: data})
}

func CommonErrorResponse(c *gin.Context, status int, message string, errors interface{}) {
	c.JSON(status, ErrorResponse{Status: status, Message: message, Errors: errors})
}