package http

import (
	"fmt"
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
)

func ReadPosition(bus messaging.QueryBus, errs ErrorMapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := bus.Ask(c.Request.Context(), query.ReadPosition{WaitlistID: c.Param("id"), Email: c.Query("email")})
		if err != nil {
			errs.Respond(c, err)
			return
		}
		position, ok := result.(query.PositionResult)
		if !ok {
			errs.Respond(c, fmt.Errorf("unexpected position result %T", result))
			return
		}
		respondSuccess(c, nethttp.StatusOK, gin.H{"position": position.Position})
	}
}
