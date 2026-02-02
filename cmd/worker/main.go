package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/claudemirbezerra/challenge-api/internal/config"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/segmentio/kafka-go"
)

func main() {
	cfg := config.Load()
	logger := logger.New(cfg.LogLevel)

	// Initialize Kafka reader
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.KafkaBrokers,
		Topic:    cfg.KafkaTopic,
		GroupID:  "challenge-api-worker",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	logger.Info("Worker started", "topic", cfg.KafkaTopic)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Process messages
	go func() {
		for {
			msg, err := reader.ReadMessage(context.Background())
			if err != nil {
				logger.Error("Error reading message", "error", err)
				continue
			}

			logger.Info("Processing message",
				"topic", msg.Topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"key", string(msg.Key),
				"value", string(msg.Value),
			)

			// Process message here
			// TODO: Add message processing logic
		}
	}()

	<-quit
	logger.Info("Worker shutting down...")
}
