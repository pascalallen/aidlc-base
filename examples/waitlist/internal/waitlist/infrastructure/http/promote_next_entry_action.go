package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
)

func PromoteNextEntry(bus messaging.CommandBus, errs ErrorMapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := bus.Dispatch(c.Request.Context(), command.PromoteNextEntry{WaitlistID: c.Param("id")}); err != nil {
			errs.Respond(c, err)
			return
		}
		respondSuccess(c, nethttp.StatusOK, nil)
	}
}
