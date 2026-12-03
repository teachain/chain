package service

import (
	"time"

	"chain/backend/internal/model"
)

// HealthService implements health-check business logic.
type HealthService struct{}

// NewHealthService creates a HealthService.
func NewHealthService() *HealthService {
	return &HealthService{}
}

// Check reports the service status.
func (s *HealthService) Check() model.HealthResponse {
	return model.HealthResponse{
		Status: "ok",
		Time:   time.Now().Format(time.RFC3339),
	}
}
