package main

import (
	"context"
	"fmt"
	"log"
	"mongogin/router"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Print startup banner
	fmt.Println("🎬 Netflix MongoDB API")
	fmt.Println("======================")

	// Environment info
	if mongoURI := os.Getenv("MONGO_URI"); mongoURI != "" {
		fmt.Println("🐳 Running in Docker container")
		fmt.Println("📊 MongoDB Admin: http://localhost:8081")
	} else {
		fmt.Println("💻 Running in local development mode")
	}

	// Initialize router
	r := router.Router()

	// Server configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		fmt.Printf("🚀 Server starting on port %s...\n", port)
		fmt.Printf("🌐 API available at: http://localhost:%s\n", port)
		fmt.Printf("💡 Health check: http://localhost:%s/\n", port)
		fmt.Printf("📋 Get movies: http://localhost:%s/api/movies\n", port)
		fmt.Println("=====================================")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	fmt.Println("✅ Server exited gracefully")
}
