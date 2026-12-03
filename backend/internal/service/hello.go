package service

import "chain/backend/internal/model"

// HelloService implements hello business logic.
type HelloService struct{}

// NewHelloService creates a HelloService.
func NewHelloService() *HelloService {
	return &HelloService{}
}

// Greet returns the greeting message.
func (s *HelloService) Greet() model.HelloResponse {
	return model.HelloResponse{Message: "Hello from Go backend!"}
}
