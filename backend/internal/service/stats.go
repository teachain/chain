package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"
)

// StatsService assembles dashboard statistics.
type StatsService struct {
	repos *repository.Repositories
}

// NewStatsService creates a StatsService.
func NewStatsService(repos *repository.Repositories) *StatsService {
	return &StatsService{repos: repos}
}

// Count returns per-user record counts; 用户数与接收者记录为全局共享。
func (s *StatsService) Count(userID uint) (*model.Stats, error) {
	users, err := s.repos.Users.Count()
	if err != nil {
		return nil, err
	}
	wallets, err := s.repos.Wallets.Count(userID)
	if err != nil {
		return nil, err
	}
	nodes, err := s.repos.Nodes.Count(userID)
	if err != nil {
		return nil, err
	}
	transfers, err := s.repos.Transfers.Count(userID)
	if err != nil {
		return nil, err
	}
	receivers, err := s.repos.Receivers.Count()
	if err != nil {
		return nil, err
	}
	return &model.Stats{
		Users:     users,
		Wallets:   wallets,
		Nodes:     nodes,
		Transfers: transfers,
		Receivers: receivers,
	}, nil
}
