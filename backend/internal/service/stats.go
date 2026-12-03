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

// Count returns record counts for every entity.
func (s *StatsService) Count() (*model.Stats, error) {
	users, err := s.repos.Users.Count()
	if err != nil {
		return nil, err
	}
	wallets, err := s.repos.Wallets.Count()
	if err != nil {
		return nil, err
	}
	nodes, err := s.repos.Nodes.Count()
	if err != nil {
		return nil, err
	}
	transfers, err := s.repos.Transfers.Count()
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
