package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"
)

// TransferService implements transfer-record business logic.
type TransferService struct {
	repo *repository.TransferRepository
}

// NewTransferService creates a TransferService.
func NewTransferService(repo *repository.TransferRepository) *TransferService {
	return &TransferService{repo: repo}
}

// List returns a page of transfers.
func (s *TransferService) List(q repository.PageQuery) ([]model.Transfer, int64, error) {
	return s.repo.List(q)
}

// Create inserts a new transfer record.
func (s *TransferService) Create(req model.TransferRequest) (*model.Transfer, error) {
	t := &model.Transfer{
		From:      req.From,
		To:        req.To,
		Value:     req.Value,
		ChainName: req.ChainName,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}
