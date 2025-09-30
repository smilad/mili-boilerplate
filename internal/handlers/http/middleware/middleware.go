package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Logger returns an echo middleware for logging
func Logger() echo.MiddlewareFunc {
	return middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: `${time_rfc3339} ${status} ${method} ${uri} ${latency_human} ${bytes_in}/${bytes_out}` + "\n",
		Output: nil, // Use default output
	})
}

// Recovery returns an echo middleware for recovery
func Recovery() echo.MiddlewareFunc {
	return middleware.Recover()
}

// CORS returns an echo middleware for CORS
func CORS() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"},
		AllowCredentials: true,
		MaxAge:           int(12 * time.Hour / time.Second),
	})
}

// RequestID returns an echo middleware for request ID
func RequestID() echo.MiddlewareFunc {
	return middleware.RequestID()
}

// Timeout returns an echo middleware for timeout
func Timeout(timeout time.Duration) echo.MiddlewareFunc {
	return middleware.TimeoutWithConfig(middleware.TimeoutConfig{
		Timeout: timeout,
	})
}
