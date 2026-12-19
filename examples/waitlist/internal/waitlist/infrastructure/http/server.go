package http

import (
	"context"
	"log/slog"
	"net"
	nethttp "net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
)

const (
	RequestTimeout    = 5 * time.Second
	BodyLimitBytes    = 1 << 20
	ShutdownTimeout   = 10 * time.Second
	readHeaderTimeout = 5 * time.Second
)

func NewRouter(commands messaging.CommandBus, queries messaging.QueryBus, logger *slog.Logger, requestTimeout time.Duration) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	errs := ErrorMapper{Logger: logger}

	router := gin.New()
	router.Use(RequestLog(logger), Recover(logger), BodyLimit(BodyLimitBytes), Deadline(requestTimeout))
	router.POST("/waitlists", CreateWaitlist(commands, errs))
	router.POST("/waitlists/:id/entries", JoinWaitlist(commands, errs))
	router.POST("/waitlists/:id/promotions", PromoteNextEntry(commands, errs))
	router.GET("/waitlists/:id", ReadWaitlistSummary(queries, errs))
	router.GET("/waitlists/:id/position", ReadPosition(queries, errs))
	return router
}

type Server struct {
	server *nethttp.Server
}

func NewServer(addr string, commands messaging.CommandBus, queries messaging.QueryBus, logger *slog.Logger) *Server {
	return &Server{server: &nethttp.Server{
		Addr:              addr,
		Handler:           NewRouter(commands, queries, logger, RequestTimeout),
		ReadHeaderTimeout: readHeaderTimeout,
	}}
}

func (s *Server) Handler() nethttp.Handler {
	return s.server.Handler
}

func (s *Server) Addr() string {
	return s.server.Addr
}

func (s *Server) Serve(listener net.Listener) error {
	return s.server.Serve(listener)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
