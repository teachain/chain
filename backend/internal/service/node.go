package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"
)

// NodeService implements chain-node business logic.
type NodeService struct {
	repo *repository.NodeRepository
}

// NewNodeService creates a NodeService.
func NewNodeService(repo *repository.NodeRepository) *NodeService {
	return &NodeService{repo: repo}
}

// List returns a page of nodes.
func (s *NodeService) List(q repository.PageQuery) ([]model.Node, int64, error) {
	return s.repo.List(q)
}

// Get returns a node by ID.
func (s *NodeService) Get(id uint) (*model.Node, error) {
	return s.repo.GetByID(id)
}

// Create adds a node.
func (s *NodeService) Create(req model.NodeRequest) (*model.Node, error) {
	n := &model.Node{
		ChainID:   req.ChainID,
		ChainName: req.ChainName,
		Endpoint:  req.Endpoint,
	}
	if err := s.repo.Create(n); err != nil {
		return nil, err
	}
	return n, nil
}

// Update modifies a node by ID.
func (s *NodeService) Update(id uint, req model.NodeRequest) (*model.Node, error) {
	n, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	n.ChainID = req.ChainID
	n.ChainName = req.ChainName
	n.Endpoint = req.Endpoint
	if err := s.repo.Update(n); err != nil {
		return nil, err
	}
	return n, nil
}

// Delete removes a node by ID.
func (s *NodeService) Delete(id uint) error {
	return s.repo.Delete(id)
}
