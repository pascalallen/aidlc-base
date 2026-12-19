package http

import (
	"fmt"
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
)

func ReadWaitlistSummary(bus messaging.QueryBus, errs ErrorMapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := bus.Ask(c.Request.Context(), query.ReadWaitlistSummary{WaitlistID: c.Param("id")})
		if err != nil {
			errs.Respond(c, err)
			return
		}
		summary, ok := result.(query.WaitlistSummary)
		if !ok {
			errs.Respond(c, fmt.Errorf("unexpected summary result %T", result))
			return
		}
		respondSuccess(c, nethttp.StatusOK, gin.H{
			"id":           summary.ID,
			"name":         summary.Name,
			"capacity":     summary.Capacity,
			"waitingCount": summary.WaitingCount,
		})
	}
}
