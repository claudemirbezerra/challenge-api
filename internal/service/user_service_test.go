package service

import (
	"context"
	"testing"
	"time"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository/mocks"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserService_CreateUser(t *testing.T) {
	tests := []struct {
		name          string
		req           *domain.CreateUserRequest
		mockSetup     func(*mocks.MockUserRepository)
		expectError   bool
		expectedEmail string
	}{
		{
			name: "successful user creation",
			req: &domain.CreateUserRequest{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
					return user.Name == "John Doe" && user.Email == "john@example.com"
				})).Return(nil).Run(func(args mock.Arguments) {
					user := args.Get(1).(*domain.User)
					user.ID = 1
					user.CreatedAt = time.Now()
					user.UpdatedAt = time.Now()
				})
			},
			expectError:   false,
			expectedEmail: "john@example.com",
		},
		{
			name: "repository error",
			req: &domain.CreateUserRequest{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("Create", mock.Anything, mock.Anything).Return(assert.AnError)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockUserRepository)
			tt.mockSetup(mockRepo)

			logger := logger.New("error")
			kafkaWriter := &kafka.Writer{}

			service := NewUserService(mockRepo, kafkaWriter, logger)
			user, err := service.CreateUser(context.Background(), tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.expectedEmail, user.Email)
				assert.Equal(t, tt.req.Name, user.Name)
				assert.NotZero(t, user.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	tests := []struct {
		name        string
		userID      int64
		mockSetup   func(*mocks.MockUserRepository)
		expectError bool
	}{
		{
			name:   "successful get user",
			userID:  1,
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("GetByID", mock.Anything, int64(1)).Return(&domain.User{
					ID:        1,
					Name:      "John Doe",
					Email:     "john@example.com",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil)
			},
			expectError: false,
		},
		{
			name:   "user not found",
			userID:  999,
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("GetByID", mock.Anything, int64(999)).Return(nil, assert.AnError)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockUserRepository)
			tt.mockSetup(mockRepo)

			logger := logger.New("error")
			kafkaWriter := &kafka.Writer{}

			service := NewUserService(mockRepo, kafkaWriter, logger)
			user, err := service.GetUser(context.Background(), tt.userID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.userID, user.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_ListUsers(t *testing.T) {
	tests := []struct {
		name        string
		mockSetup   func(*mocks.MockUserRepository)
		expectError bool
		expectedLen int
	}{
		{
			name: "successful list users",
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("List", mock.Anything).Return([]*domain.User{
					{
						ID:        1,
						Name:      "John Doe",
						Email:     "john@example.com",
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
					},
					{
						ID:        2,
						Name:      "Jane Doe",
						Email:     "jane@example.com",
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
					},
				}, nil)
			},
			expectError: false,
			expectedLen: 2,
		},
		{
			name: "empty list",
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("List", mock.Anything).Return([]*domain.User{}, nil)
			},
			expectError: false,
			expectedLen: 0,
		},
		{
			name: "repository error",
			mockSetup: func(mockRepo *mocks.MockUserRepository) {
				mockRepo.On("List", mock.Anything).Return(nil, assert.AnError)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockUserRepository)
			tt.mockSetup(mockRepo)

			logger := logger.New("error")
			kafkaWriter := &kafka.Writer{}

			service := NewUserService(mockRepo, kafkaWriter, logger)
			users, err := service.ListUsers(context.Background())

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, users)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, users)
				assert.Len(t, users, tt.expectedLen)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
