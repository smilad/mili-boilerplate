package http

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// SetupMiddleware configures all HTTP middleware
func SetupMiddleware(e *echo.Echo, readTimeout int) {
	// Logger middleware
	e.Use(middleware.Logger())

	// Recovery middleware
	e.Use(middleware.Recover())

	// CORS middleware
	e.Use(middleware.CORS())

	// Request ID middleware
	e.Use(middleware.RequestID())

	// Timeout middleware
	e.Use(middleware.TimeoutWithConfig(middleware.TimeoutConfig{
		Timeout: time.Duration(readTimeout) * time.Second,
	}))
}
