package http

import (
	"fmt"
	"log/slog"
	nethttp "net/http"

	"github.com/gin-gonic/gin"
)

func Recover(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				route := c.FullPath()
				if route == "" {
					route = "unmatched"
				}
				logger.Error("panic recovered", "type", fmt.Sprintf("%T", recovered), "route", route)
				c.Abort()
				respondError(c, nethttp.StatusInternalServerError, internalErrorMessage)
			}
		}()
		c.Next()
	}
}
