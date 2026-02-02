package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db     *sql.DB
	redis  *redis.Client
	logger *logger.Logger
}

func NewHealthHandler(db *sql.DB, redis *redis.Client, logger *logger.Logger) *HealthHandler {
	return &HealthHandler{
		db:     db,
		redis:  redis,
		logger: logger,
	}
}

// Health godoc
// @Summary      Health check
// @Description  Verifica o status da API e das dependências (database e Redis)
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Router       /health [get]
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"status": "ok",
	}

	// Check database
	if err := h.db.Ping(); err != nil {
		status["database"] = "unhealthy"
		h.logger.Error("Database health check failed", "error", err)
	} else {
		status["database"] = "healthy"
	}

	// Check Redis
	if err := h.redis.Ping(r.Context()).Err(); err != nil {
		status["redis"] = "unhealthy"
		h.logger.Error("Redis health check failed", "error", err)
	} else {
		status["redis"] = "healthy"
	}

	statusCode := http.StatusOK
	if status["database"] != "healthy" || status["redis"] != "healthy" {
		statusCode = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(status)
}
