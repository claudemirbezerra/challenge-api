package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository"
	"github.com/segmentio/kafka-go"
)

type UserService interface {
	CreateUser(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error)
	GetUser(ctx context.Context, id int64) (*domain.User, error)
	ListUsers(ctx context.Context) ([]*domain.User, error)
}

type userService struct {
	repo        repository.UserRepository
	kafkaWriter *kafka.Writer
	logger      *logger.Logger
}

func NewUserService(repo repository.UserRepository, kafkaWriter *kafka.Writer, logger *logger.Logger) UserService {
	return &userService{
		repo:        repo,
		kafkaWriter: kafkaWriter,
		logger:      logger,
	}
}

func (s *userService) CreateUser(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error) {
	user := &domain.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish event to Kafka
	event := map[string]interface{}{
		"type":    "user.created",
		"user_id": user.ID,
		"email":   user.Email,
	}
	eventJSON, _ := json.Marshal(event)

	if err := s.kafkaWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(fmt.Sprintf("user:%d", user.ID)),
		Value: eventJSON,
	}); err != nil {
		s.logger.Warn("Failed to publish event to Kafka", "error", err)
	}

	s.logger.Info("User created", "user_id", user.ID, "email", user.Email)

	return user, nil
}

func (s *userService) GetUser(ctx context.Context, id int64) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context) ([]*domain.User, error) {
	return s.repo.List(ctx)
}
