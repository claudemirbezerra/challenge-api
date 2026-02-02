package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/claudemirbezerra/challenge-api/docs"
	"github.com/claudemirbezerra/challenge-api/internal/config"
	"github.com/claudemirbezerra/challenge-api/internal/handler"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository"
	"github.com/claudemirbezerra/challenge-api/internal/service"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Challenge API
// @version         1.0
// @description     API para gerenciamento de usuários
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @schemes http https

func main() {
	// Initialize Swagger docs
	_ = docs.SwaggerInfo

	cfg := config.Load()
	logger := logger.New(cfg.LogLevel)

	// Initialize database
	db, err := repository.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient := repository.NewRedisClient(cfg.RedisURL)
	defer redisClient.Close()

	// Initialize Kafka
	kafkaWriter := repository.NewKafkaWriter(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer kafkaWriter.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db, redisClient)

	// Initialize services
	userService := service.NewUserService(userRepo, kafkaWriter, logger)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, logger)
	healthHandler := handler.NewHealthHandler(db, redisClient, logger)

	// Setup router
	router := mux.NewRouter()
	router.HandleFunc("/health", healthHandler.Health).Methods("GET")
	router.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	router.HandleFunc("/users", userHandler.ListUsers).Methods("GET")
	
	// Swagger documentation
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting API server", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	logger.Info("Server exited")
}
