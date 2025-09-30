package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	httphandler "clean-arch/internal/handlers/http"
	"clean-arch/pkg/config"

	"github.com/labstack/echo/v4"
)

// HTTPServer represents the HTTP server
type HTTPServer struct {
	config     *config.Config
	echo       *echo.Echo
	httpServer *http.Server
}

// NewHTTPServer creates a new HTTP server instance
func NewHTTPServer(cfg *config.Config, userHandler *httphandler.UserHandler) *HTTPServer {
	// Create Echo instance
	e := echo.New()

	// Setup middleware
	SetupMiddleware(e, cfg.Server.ReadTimeout)

	// Setup routes
	SetupRoutes(e, userHandler)

	return &HTTPServer{
		config: cfg,
		echo:   e,
	}
}

// Start starts the HTTP server
func (s *HTTPServer) Start() error {
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port),
		Handler:      s.echo,
		ReadTimeout:  time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.config.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(s.config.Server.IdleTimeout) * time.Second,
	}

	return s.echo.StartServer(s.httpServer)
}

// Stop gracefully stops the HTTP server
func (s *HTTPServer) Stop(ctx context.Context) error {
	if s.httpServer != nil {
		return s.echo.Shutdown(ctx)
	}
	return nil
}
