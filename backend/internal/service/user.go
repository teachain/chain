package service

import (
	"errors"
	"time"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// UserService implements user business logic.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a UserService.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// List returns a page of users.
func (s *UserService) List(q repository.PageQuery) ([]model.User, int64, error) {
	return s.repo.List(q)
}

// Get returns a user by ID.
func (s *UserService) Get(id uint) (*model.User, error) {
	return s.repo.GetByID(id)
}

// Create adds a user with a hashed password.
func (s *UserService) Create(req model.UserRequest) (*model.User, error) {
	if req.Password == "" {
		return nil, errors.New("密码不能为空")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &model.User{Username: req.Username, Password: string(hash)}
	if err := s.repo.Create(u); err != nil {
		if isDuplicate(err) {
			return nil, errors.New("用户名已存在")
		}
		return nil, err
	}
	return u, nil
}

// Update modifies a user; an empty password keeps the old one.
func (s *UserService) Update(id uint, req model.UserRequest) (*model.User, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	u.Username = req.Username
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		u.Password = string(hash)
	}
	if err := s.repo.Update(u); err != nil {
		if isDuplicate(err) {
			return nil, errors.New("用户名已存在")
		}
		return nil, err
	}
	return u, nil
}

// Delete removes a user by ID.
func (s *UserService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// Login verifies the credentials and records the login time.
func (s *UserService) Login(req model.LoginRequest) (*model.User, error) {
	u, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)) != nil {
		return nil, errors.New("用户名或密码错误")
	}
	now := time.Now()
	if err := s.repo.UpdateLastLogin(u.ID, now); err != nil {
		return nil, err
	}
	u.LastLoginAt = &now
	return u, nil
}
