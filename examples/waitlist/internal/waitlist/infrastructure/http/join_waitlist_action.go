package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
)

func JoinWaitlist(bus messaging.CommandBus, errs ErrorMapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email string `json:"email"`
		}
		if !readJSON(c, &body) {
			return
		}
		entryID := ulid.Make()
		if err := bus.Dispatch(c.Request.Context(), command.JoinWaitlist{ID: entryID, WaitlistID: c.Param("id"), Email: body.Email}); err != nil {
			errs.Respond(c, err)
			return
		}
		respondSuccess(c, nethttp.StatusCreated, gin.H{"id": entryID.String()})
	}
}
