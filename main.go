package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Go-REST-API-app/config"
	"Go-REST-API-app/database"
	"Go-REST-API-app/routes"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to MongoDB
	db, err := database.Connect(cfg.MongoURI, cfg.DBName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.Disconnect()

	log.Printf("Connected to MongoDB database: %s", cfg.DBName)

	// Setup router
	router := routes.Setup(db)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server running on http://localhost:%s", cfg.Port)
		log.Printf("📋 API Endpoints:")
		log.Printf("   GET    /api/v1/health")
		log.Printf("   GET    /api/v1/products")
		log.Printf("   GET    /api/v1/products/:id")
		log.Printf("   POST   /api/v1/products")
		log.Printf("   PUT    /api/v1/products/:id")
		log.Printf("   DELETE /api/v1/products/:id")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}
	log.Println("Server exited gracefully")
}
