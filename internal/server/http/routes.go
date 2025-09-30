package http

import (
	"net/http"

	httphandler "clean-arch/internal/handlers/http"

	"github.com/labstack/echo/v4"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(e *echo.Echo, userHandler *httphandler.UserHandler) {
	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// API v1 routes
	v1 := e.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			users.GET("", userHandler.ListUsers)
		}
	}
}
