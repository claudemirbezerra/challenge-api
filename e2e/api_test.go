package e2e

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/handler"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/repository"
	"github.com/claudemirbezerra/challenge-api/internal/service"
	"github.com/gorilla/mux"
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

var (
	testDB        *sql.DB
	testRedis     *redisclient.Client
	testServer    *http.Server
	testServerURL string
)

func setupE2E(t *testing.T) {
	ctx := context.Background()

	// Setup PostgreSQL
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

	testDB, err = sql.Open("postgres", connStr)
	require.NoError(t, err)

	// Create users table
	_, err = testDB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)
	`)
	require.NoError(t, err)

	// Setup Redis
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

	testRedis = redisclient.NewClient(&redisclient.Options{
		Addr: redisAddr,
	})

	// Test Redis connection
	_, err = testRedis.Ping(ctx).Result()
	require.NoError(t, err)

	// Setup application
	logger := logger.New("error")
	userRepo := repository.NewUserRepository(testDB, testRedis)
	kafkaWriter := &kafka.Writer{} // Mock Kafka for e2e tests
	userService := service.NewUserService(userRepo, kafkaWriter, logger)
	userHandler := handler.NewUserHandler(userService, logger)
	healthHandler := handler.NewHealthHandler(testDB, testRedis, logger)

	// Setup router
	router := mux.NewRouter()
	router.HandleFunc("/health", healthHandler.Health).Methods("GET")
	router.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	router.HandleFunc("/users", userHandler.ListUsers).Methods("GET")

	// Start test server on a random port
	listener, err := net.Listen("tcp", ":0")
	require.NoError(t, err)

	testServer = &http.Server{
		Handler: router,
	}

	go func() {
		if err := testServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			t.Logf("Server error: %v", err)
		}
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Get the actual port
	port := listener.Addr().(*net.TCPAddr).Port
	testServerURL = fmt.Sprintf("http://localhost:%d", port)

	// Cleanup function
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		testServer.Shutdown(ctx)
		testDB.Close()
		testRedis.Close()
		postgresContainer.Terminate(ctx)
		redisContainer.Terminate(ctx)
	})
}

func TestE2E_HealthCheck(t *testing.T) {
	setupE2E(t)

	resp, err := http.Get(testServerURL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var status map[string]string
	err = json.NewDecoder(resp.Body).Decode(&status)
	assert.NoError(t, err)
	assert.Equal(t, "ok", status["status"])
}

func TestE2E_CreateUser(t *testing.T) {
	setupE2E(t)

	t.Run("create user successfully", func(t *testing.T) {
		reqBody := domain.CreateUserRequest{
			Name:  "E2E Test User",
			Email: "e2e@example.com",
		}

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		resp, err := http.Post(testServerURL+"/users", "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var user domain.User
		err = json.NewDecoder(resp.Body).Decode(&user)
		assert.NoError(t, err)
		assert.NotZero(t, user.ID)
		assert.Equal(t, reqBody.Name, user.Name)
		assert.Equal(t, reqBody.Email, user.Email)
	})

	t.Run("create user with invalid body", func(t *testing.T) {
		resp, err := http.Post(testServerURL+"/users", "application/json", bytes.NewBufferString("invalid json"))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestE2E_GetUser(t *testing.T) {
	setupE2E(t)

	// Create a user first
	reqBody := domain.CreateUserRequest{
		Name:  "Get E2E User",
		Email: "gete2e@example.com",
	}

	body, err := json.Marshal(reqBody)
	require.NoError(t, err)

	createResp, err := http.Post(testServerURL+"/users", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer createResp.Body.Close()

	var createdUser domain.User
	err = json.NewDecoder(createResp.Body).Decode(&createdUser)
	require.NoError(t, err)

	t.Run("get existing user", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/users/%d", testServerURL, createdUser.ID))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var user domain.User
		err = json.NewDecoder(resp.Body).Decode(&user)
		assert.NoError(t, err)
		assert.Equal(t, createdUser.ID, user.ID)
		assert.Equal(t, createdUser.Name, user.Name)
		assert.Equal(t, createdUser.Email, user.Email)
	})

	t.Run("get non-existent user", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/users/99999", testServerURL))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestE2E_ListUsers(t *testing.T) {
	setupE2E(t)

	// Create multiple users
	users := []domain.CreateUserRequest{
		{Name: "User 1", Email: "user1@example.com"},
		{Name: "User 2", Email: "user2@example.com"},
		{Name: "User 3", Email: "user3@example.com"},
	}

	for _, reqBody := range users {
		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		resp, err := http.Post(testServerURL+"/users", "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		resp.Body.Close()
	}

	// List users
	resp, err := http.Get(testServerURL + "/users")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var usersList []*domain.User
	err = json.NewDecoder(resp.Body).Decode(&usersList)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(usersList), 3)
}

func TestE2E_FullFlow(t *testing.T) {
	setupE2E(t)

	// 1. Health check
	healthResp, err := http.Get(testServerURL + "/health")
	require.NoError(t, err)
	healthResp.Body.Close()
	assert.Equal(t, http.StatusOK, healthResp.StatusCode)

	// 2. Create user
	createReq := domain.CreateUserRequest{
		Name:  "Full Flow User",
		Email: "fullflow@example.com",
	}
	body, err := json.Marshal(createReq)
	require.NoError(t, err)

	createResp, err := http.Post(testServerURL+"/users", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer createResp.Body.Close()
	assert.Equal(t, http.StatusCreated, createResp.StatusCode)

	var createdUser domain.User
	err = json.NewDecoder(createResp.Body).Decode(&createdUser)
	require.NoError(t, err)

	// 3. Get user
	getResp, err := http.Get(fmt.Sprintf("%s/users/%d", testServerURL, createdUser.ID))
	require.NoError(t, err)
	defer getResp.Body.Close()
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	// 4. List users
	listResp, err := http.Get(testServerURL + "/users")
	require.NoError(t, err)
	defer listResp.Body.Close()
	assert.Equal(t, http.StatusOK, listResp.StatusCode)

	var usersList []*domain.User
	err = json.NewDecoder(listResp.Body).Decode(&usersList)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(usersList), 1)
}
