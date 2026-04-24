package server

import (
	"context"
	"errors"
	database "mein_todo_api/database/models"
	"mein_todo_api/internal/configuration"
	"mein_todo_api/internal/internal_db"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"
)

type Server struct {
	logger   *zap.Logger
	handler  *echo.Echo
	config   *configuration.AppConfig
	queries  *database.Queries
	database *internal_db.Database
	//tokenService *token.Service
}

func ListenAndServe(
	logger *zap.Logger,
	config *configuration.AppConfig,
	queries *database.Queries,
	database *internal_db.Database,
) *Server {
	echoServer := echo.New()
	echoServer.GET("/swagger/*", echoSwagger.WrapHandler)

	echoServer.GET("/", func(c echo.Context) error {
		return c.JSON(200, struct {
			Message string `json:"message"`
		}{Message: "test"})
	})

	server := &Server{
		logger:   logger,
		handler:  echoServer,
		config:   config,
		queries:  queries,
		database: database,
	}

	server.RegisterMiddlewares()

	server.RegisterPublicEndpoints()

	server.RegisterPrivateEndpoints()

	server.RunServer()

	return server
}

func (server *Server) RunServer() {
	httpServer := &http.Server{
		Addr:    server.config.Port,
		Handler: server.handler,
	}

	go func() {
		server.logger.Info("Server started on port", zap.String("port", server.config.Port))

		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			server.logger.Error("HTTP server error: ", zap.Error(err))
		}

		server.logger.Info("Stopped serving new connections.")
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		server.logger.Fatal("HTTP close error:", zap.Error(err))
	}

	server.logger.Info("Graceful shutdown complete.")
}
