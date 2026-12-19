package http

import (
	"encoding/json"
	"io"
	nethttp "net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
)

func readJSON(c *gin.Context, destination any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(destination); err != nil {
		respondInvalidBody(c)
		return false
	}
	if _, err := decoder.Token(); err != io.EOF {
		respondInvalidBody(c)
		return false
	}
	return true
}

func CreateWaitlist(bus messaging.CommandBus, errs ErrorMapper) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Name     string `json:"name"`
			Capacity int64  `json:"capacity"`
		}
		if !readJSON(c, &body) {
			return
		}
		id := ulid.Make()
		if err := bus.Dispatch(c.Request.Context(), command.CreateWaitlist{ID: id, Name: body.Name, Capacity: body.Capacity}); err != nil {
			errs.Respond(c, err)
			return
		}
		respondSuccess(c, nethttp.StatusCreated, gin.H{
			"id":       id.String(),
			"name":     strings.TrimSpace(body.Name),
			"capacity": body.Capacity,
		})
	}
}
