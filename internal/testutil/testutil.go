package testutil

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"time"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	redisclient "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	redismodule "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
	_ "github.com/lib/pq"
	"testing"
)

// SetupTestDB creates a test PostgreSQL database using testcontainers
func SetupTestDB(t *testing.T) (*sql.DB, func()) {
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

// SetupTestRedis creates a test Redis instance using testcontainers
func SetupTestRedis(t *testing.T) (*redisclient.Client, func()) {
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
	redisAddr := parseRedisAddr(redisConnStr)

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

// CreateTestUser creates a test user with default values
func CreateTestUser() *domain.User {
	return &domain.User{
		Name:  "Test User",
		Email: "test@example.com",
	}
}

// CreateTestUserRequest creates a test user request with default values
func CreateTestUserRequest() *domain.CreateUserRequest {
	return &domain.CreateUserRequest{
		Name:  "Test User",
		Email: "test@example.com",
	}
}

// parseRedisAddr extracts host:port from a Redis connection string
// Handles both "redis://host:port" and "host:port" formats
func parseRedisAddr(connStr string) string {
	if strings.HasPrefix(connStr, "redis://") || strings.HasPrefix(connStr, "rediss://") {
		parsedURL, err := url.Parse(connStr)
		if err != nil {
			// If parsing fails, try to remove prefix manually
			return strings.TrimPrefix(strings.TrimPrefix(connStr, "redis://"), "rediss://")
		}
		return parsedURL.Host
	}
	return connStr
}
