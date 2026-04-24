package server

import (
	"mein_todo_api/internal/api"
	"mein_todo_api/internal/api/api_error"
	"mein_todo_api/internal/api/logger_conn"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

func (server *Server) RegisterMiddlewares() {
	server.handler.Use(middleware.Secure())
	server.handler.Use(middleware.CORS())
	server.handler.Use(middleware.ContextTimeout(120 * time.Second))
	server.handler.Use(middleware.Recover())
	server.handler.Use(middleware.BodyLimit("5M"))
	server.handler.Use(middleware.RequestID())
	server.handler.Use(logger_conn.ZapLogger(server.logger))

	// Use redis??
	config := middleware.RateLimiterConfig{
		Skipper: middleware.DefaultSkipper,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(10), // 20 requests per second per key (client IP)
				Burst:     10,             // 20 requests burst limit
				ExpiresIn: 2 * time.Minute,
			},
		),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			id := ctx.RealIP()
			return id, nil
		},
		ErrorHandler: func(context echo.Context, err error) error {
			return api.EchoResponseFromError(&context, api_error.ErrForbidden)
		},
		DenyHandler: func(context echo.Context, identifier string, err error) error {
			return api.EchoResponseFromError(&context, api_error.ErrForbidden)
		},
	}

	server.handler.Use(middleware.RateLimiterWithConfig(config))
}
