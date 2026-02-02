package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/claudemirbezerra/challenge-api/internal/domain"
	"github.com/claudemirbezerra/challenge-api/internal/logger"
	"github.com/claudemirbezerra/challenge-api/internal/service/mocks"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*mocks.MockUserService)
		expectedStatus int
		expectError    bool
	}{
		{
			name: "successful user creation",
			requestBody: domain.CreateUserRequest{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("CreateUser", mock.Anything, mock.MatchedBy(func(req *domain.CreateUserRequest) bool {
					return req.Name == "John Doe" && req.Email == "john@example.com"
				})).Return(&domain.User{
					ID:        1,
					Name:      "John Doe",
					Email:     "john@example.com",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectError:    false,
		},
		{
			name:        "invalid request body",
			requestBody: "invalid json",
			mockSetup:   func(mockService *mocks.MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectError:    false,
		},
		{
			name: "service error",
			requestBody: domain.CreateUserRequest{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("CreateUser", mock.Anything, mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockUserService)
			tt.mockSetup(mockService)

			logger := logger.New("error")
			handler := NewUserHandler(mockService, logger)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateUser(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetUser(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		mockSetup      func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:   "successful get user",
			userID: "1",
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("GetUser", mock.Anything, int64(1)).Return(&domain.User{
					ID:        1,
					Name:      "John Doe",
					Email:     "john@example.com",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "invalid user ID",
			userID: "invalid",
			mockSetup: func(mockService *mocks.MockUserService) {
				// No mock call expected
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "user not found",
			userID: "999",
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("GetUser", mock.Anything, int64(999)).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockUserService)
			tt.mockSetup(mockService)

			logger := logger.New("error")
			handler := NewUserHandler(mockService, logger)

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.userID})
			w := httptest.NewRecorder()

			handler.GetUser(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_ListUsers(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*mocks.MockUserService)
		expectedStatus int
		expectError    bool
	}{
		{
			name: "successful list users",
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("ListUsers", mock.Anything).Return([]*domain.User{
					{
						ID:        1,
						Name:      "John Doe",
						Email:     "john@example.com",
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
					},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name: "service error",
			mockSetup: func(mockService *mocks.MockUserService) {
				mockService.On("ListUsers", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockUserService)
			tt.mockSetup(mockService)

			logger := logger.New("error")
			handler := NewUserHandler(mockService, logger)

			req := httptest.NewRequest(http.MethodGet, "/users", nil)
			w := httptest.NewRecorder()

			handler.ListUsers(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}
