package integration

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository"
	"github.com/claudemirbezerra/challenge-api/internal/service"
	redisclient "github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	redismodule "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
	_ "github.com/lib/pq"
)

func setupIntegrationDB(t *testing.T) (*sql.DB, func()) {
	ctx := context.Background()

	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err)

	// Create users table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)
	`)
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
		postgresContainer.Terminate(ctx)
	}

	return db, cleanup
}

func setupIntegrationRedis(t *testing.T) (*redisclient.Client, func()) {
	ctx := context.Background()

	redisContainer, err := redismodule.RunContainer(ctx,
		testcontainers.WithImage("redis:7-alpine"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	redisConnStr, err := redisContainer.ConnectionString(ctx)
	require.NoError(t, err)

	// Parse Redis URL to extract host:port
	// ConnectionString returns "redis://host:port", but redis.NewClient expects "host:port"
	redisAddr := redisConnStr
	if strings.HasPrefix(redisConnStr, "redis://") || strings.HasPrefix(redisConnStr, "rediss://") {
		parsedURL, err := url.Parse(redisConnStr)
		require.NoError(t, err)
		redisAddr = parsedURL.Host
	}

	client := redisclient.NewClient(&redisclient.Options{
		Addr: redisAddr,
	})

	// Test connection
	_, err = client.Ping(ctx).Result()
	require.NoError(t, err)

	cleanup := func() {
		client.Close()
		redisContainer.Terminate(ctx)
	}

	return client, cleanup
}

func TestUserServiceIntegration_CreateUser(t *testing.T) {
	db, cleanupDB := setupIntegrationDB(t)
	defer cleanupDB()

	redisClient, cleanupRedis := setupIntegrationRedis(t)
	defer cleanupRedis()

	userRepo := repository.NewUserRepository(db, redisClient)
	logger := logger.New("error")
	kafkaWriter := &kafka.Writer{} // Mock Kafka writer for integration tests
	userService := service.NewUserService(userRepo, kafkaWriter, logger)

	ctx := context.Background()

	t.Run("create and retrieve user", func(t *testing.T) {
		req := &domain.CreateUserRequest{
			Name:  "Integration Test User",
			Email: "integration@example.com",
		}

		// Create user
		user, err := userService.CreateUser(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.NotZero(t, user.ID)
		assert.Equal(t, req.Name, user.Name)
		assert.Equal(t, req.Email, user.Email)

		// Retrieve user
		retrievedUser, err := userService.GetUser(ctx, user.ID)
		assert.NoError(t, err)
		assert.NotNil(t, retrievedUser)
		assert.Equal(t, user.ID, retrievedUser.ID)
		assert.Equal(t, user.Name, retrievedUser.Name)
		assert.Equal(t, user.Email, retrievedUser.Email)
	})

	t.Run("list all users", func(t *testing.T) {
		// Create multiple users
		req1 := &domain.CreateUserRequest{
			Name:  "User 1",
			Email: "user1@example.com",
		}
		req2 := &domain.CreateUserRequest{
			Name:  "User 2",
			Email: "user2@example.com",
		}

		user1, err := userService.CreateUser(ctx, req1)
		require.NoError(t, err)
		user2, err := userService.CreateUser(ctx, req2)
		require.NoError(t, err)

		// List users
		users, err := userService.ListUsers(ctx)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, len(users), 2)

		// Verify users are in the list
		userIDs := make(map[int64]bool)
		for _, u := range users {
			userIDs[u.ID] = true
		}
		assert.True(t, userIDs[user1.ID])
		assert.True(t, userIDs[user2.ID])
	})
}

func TestUserServiceIntegration_GetUser(t *testing.T) {
	db, cleanupDB := setupIntegrationDB(t)
	defer cleanupDB()

	redisClient, cleanupRedis := setupIntegrationRedis(t)
	defer cleanupRedis()

	userRepo := repository.NewUserRepository(db, redisClient)
	logger := logger.New("error")
	kafkaWriter := &kafka.Writer{}
	userService := service.NewUserService(userRepo, kafkaWriter, logger)

	ctx := context.Background()

	t.Run("get non-existent user", func(t *testing.T) {
		user, err := userService.GetUser(ctx, 99999)
		assert.Error(t, err)
		assert.Nil(t, user)
	})

	t.Run("cache behavior", func(t *testing.T) {
		// Create user
		req := &domain.CreateUserRequest{
			Name:  "Cache Test User",
			Email: "cache@example.com",
		}
		user, err := userService.CreateUser(ctx, req)
		require.NoError(t, err)

		// First call - should hit database
		retrievedUser1, err := userService.GetUser(ctx, user.ID)
		assert.NoError(t, err)
		assert.NotNil(t, retrievedUser1)

		// Second call - should hit cache
		retrievedUser2, err := userService.GetUser(ctx, user.ID)
		assert.NoError(t, err)
		assert.NotNil(t, retrievedUser2)
		assert.Equal(t, retrievedUser1.ID, retrievedUser2.ID)
	})
}
