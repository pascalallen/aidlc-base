package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
)

const internalErrorMessage = "internal error"

func respondSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"status": "success", "data": data})
}

func respondFail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"status": "fail", "data": gin.H{"message": message}})
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"status": "error", "message": message})
}

func respondInvalidBody(c *gin.Context) {
	respondFail(c, nethttp.StatusUnprocessableEntity, "invalid input: the request body cannot be read")
}
