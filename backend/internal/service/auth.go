package service

import (
	"time"

	"chain/backend/internal/auth"
	"chain/backend/internal/model"
)

// AuthService verifies credentials and issues tokens.
type AuthService struct {
	users  *UserService
	secret string
	ttl    time.Duration
}

// NewAuthService creates an AuthService.
func NewAuthService(users *UserService, secret string) *AuthService {
	return &AuthService{users: users, secret: secret, ttl: 24 * time.Hour}
}

// Login verifies the credentials and returns a signed token with the user.
func (s *AuthService) Login(req model.LoginRequest) (*model.LoginResponse, error) {
	u, err := s.users.Login(req)
	if err != nil {
		return nil, err
	}
	token := auth.Sign(u.ID, s.secret, s.ttl)
	return &model.LoginResponse{Token: token, User: u}, nil
}
