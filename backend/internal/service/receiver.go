package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"
)

// ReceiverService implements receiver-record business logic.
type ReceiverService struct {
	repo *repository.ReceiverRepository
}

// NewReceiverService creates a ReceiverService.
func NewReceiverService(repo *repository.ReceiverRepository) *ReceiverService {
	return &ReceiverService{repo: repo}
}

// List returns a page of receivers.
func (s *ReceiverService) List(q repository.PageQuery) ([]model.Receiver, int64, error) {
	return s.repo.List(q)
}

// Create inserts a new receiver record.
func (s *ReceiverService) Create(req model.ReceiverRequest) (*model.Receiver, error) {
	rc := &model.Receiver{To: req.To}
	if err := s.repo.Create(rc); err != nil {
		return nil, err
	}
	return rc, nil
}
