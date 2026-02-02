package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/handler"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository"
	"github.com/claudemirbezerra/challenge-api/internal/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserHandlerIntegration_CreateUser(t *testing.T) {
	db, cleanupDB := setupIntegrationDB(t)
	defer cleanupDB()

	redisClient, cleanupRedis := setupIntegrationRedis(t)
	defer cleanupRedis()

	userRepo := repository.NewUserRepository(db, redisClient)
	logger := logger.New("error")
	kafkaWriter := &kafka.Writer{}
	userService := service.NewUserService(userRepo, kafkaWriter, logger)
	userHandler := handler.NewUserHandler(userService, logger)

	t.Run("successful user creation via handler", func(t *testing.T) {
		reqBody := domain.CreateUserRequest{
			Name:  "Handler Test User",
			Email: "handler@example.com",
		}

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		userHandler.CreateUser(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var user domain.User
		err = json.NewDecoder(w.Body).Decode(&user)
		assert.NoError(t, err)
		assert.NotZero(t, user.ID)
		assert.Equal(t, reqBody.Name, user.Name)
		assert.Equal(t, reqBody.Email, user.Email)
	})

	t.Run("invalid request body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		userHandler.CreateUser(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestUserHandlerIntegration_GetUser(t *testing.T) {
	db, cleanupDB := setupIntegrationDB(t)
	defer cleanupDB()

	redisClient, cleanupRedis := setupIntegrationRedis(t)
	defer cleanupRedis()

	userRepo := repository.NewUserRepository(db, redisClient)
	logger := logger.New("error")
	kafkaWriter := &kafka.Writer{}
	userService := service.NewUserService(userRepo, kafkaWriter, logger)
	userHandler := handler.NewUserHandler(userService, logger)

	ctx := context.Background()

	t.Run("get user via handler", func(t *testing.T) {
		// Create user first
		reqBody := domain.CreateUserRequest{
			Name:  "Get Test User",
			Email: "get@example.com",
		}
		user, err := userService.CreateUser(ctx, &reqBody)
		require.NoError(t, err)

		// Get user via handler
		userIDStr := fmt.Sprintf("%d", user.ID)
		req := httptest.NewRequest(http.MethodGet, "/users/"+userIDStr, nil)
		req = mux.SetURLVars(req, map[string]string{"id": userIDStr})
		w := httptest.NewRecorder()

		userHandler.GetUser(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var retrievedUser domain.User
		err = json.NewDecoder(w.Body).Decode(&retrievedUser)
		assert.NoError(t, err)
		assert.Equal(t, user.ID, retrievedUser.ID)
		assert.Equal(t, user.Name, retrievedUser.Name)
		assert.Equal(t, user.Email, retrievedUser.Email)
	})

	t.Run("get non-existent user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/99999", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "99999"})
		w := httptest.NewRecorder()

		userHandler.GetUser(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestUserHandlerIntegration_ListUsers(t *testing.T) {
	db, cleanupDB := setupIntegrationDB(t)
	defer cleanupDB()

	redisClient, cleanupRedis := setupIntegrationRedis(t)
	defer cleanupRedis()

	userRepo := repository.NewUserRepository(db, redisClient)
	logger := logger.New("error")
	kafkaWriter := &kafka.Writer{}
	userService := service.NewUserService(userRepo, kafkaWriter, logger)
	userHandler := handler.NewUserHandler(userService, logger)

	ctx := context.Background()

	t.Run("list users via handler", func(t *testing.T) {
		// Create some users
		req1 := domain.CreateUserRequest{
			Name:  "List User 1",
			Email: "list1@example.com",
		}
		req2 := domain.CreateUserRequest{
			Name:  "List User 2",
			Email: "list2@example.com",
		}

		_, err := userService.CreateUser(ctx, &req1)
		require.NoError(t, err)
		_, err = userService.CreateUser(ctx, &req2)
		require.NoError(t, err)

		// List users via handler
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		w := httptest.NewRecorder()

		userHandler.ListUsers(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var users []*domain.User
		err = json.NewDecoder(w.Body).Decode(&users)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, len(users), 2)
	})
}
