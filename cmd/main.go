package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	appfx "clean-arch/application/fx"

	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		appfx.Module,
		fx.NopLogger, // Disable fx logger for cleaner output
	)

	// Start the application
	if err := app.Err(); err != nil {
		log.Fatal("Failed to create application:", err)
	}

	// Create a context that will be cancelled on interrupt
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start the application in a goroutine
	go func() {
		if err := app.Start(ctx); err != nil {
			log.Fatal("Failed to start application:", err)
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()

	log.Println("Shutting down gracefully...")

	// Create a new context with timeout for shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop the application
	if err := app.Stop(shutdownCtx); err != nil {
		log.Fatal("Failed to stop application:", err)
	}

	log.Println("Application stopped")
}
