package http

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	nethttp "net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

const unavailableMessage = "service unavailable"

type ErrorMapper struct {
	Logger *slog.Logger
}

func (m ErrorMapper) Respond(c *gin.Context, err error) {
	var commitFailure messaging.CommitFailure
	switch {
	case errors.As(err, &commitFailure):
		m.respondUnnamed(c, err)
	case errors.Is(c.Request.Context().Err(), context.DeadlineExceeded):
		respondError(c, nethttp.StatusServiceUnavailable, unavailableMessage)
	case errors.Is(err, domain.ErrInvalidInput):
		respondFail(c, nethttp.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrUnknownWaitlist), errors.Is(err, query.ErrNoWaitingEntry):
		respondFail(c, nethttp.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrRepeatedEmail), errors.Is(err, domain.ErrFullWaitlist), errors.Is(err, domain.ErrEmptyWaitlist):
		respondFail(c, nethttp.StatusConflict, err.Error())
	case isConnectionFailure(err):
		respondError(c, nethttp.StatusServiceUnavailable, unavailableMessage)
	default:
		m.respondUnnamed(c, err)
	}
}

func (m ErrorMapper) respondUnnamed(c *gin.Context, err error) {
	m.Logger.Error("unnamed failure", "type", fmt.Sprintf("%T", err), "detail", failureDetail(err))
	respondError(c, nethttp.StatusInternalServerError, internalErrorMessage)
}

func failureDetail(err error) string {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return fmt.Sprintf("code=%s constraint=%s", pqErr.Code, pqErr.Constraint)
	}
	return err.Error()
}

func isConnectionFailure(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		code := string(pqErr.Code)
		return strings.HasPrefix(code, "08") || code == "57P01" || code == "57P02" || code == "57P03"
	}
	if errors.Is(err, driver.ErrBadConn) || errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}
