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

// List returns a page of nodes owned by userID.
func (s *NodeService) List(userID uint, q repository.PageQuery) ([]model.Node, int64, error) {
	return s.repo.List(userID, q)
}

// Get returns a node by ID if owned by userID.
func (s *NodeService) Get(userID, id uint) (*model.Node, error) {
	n, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return nil, err
	}
	return n, nil
}

// Create adds a node owned by userID.
func (s *NodeService) Create(userID uint, req model.NodeRequest) (*model.Node, error) {
	n := &model.Node{
		UserID:    userID,
		ChainID:   req.ChainID,
		ChainName: req.ChainName,
		Endpoint:  req.Endpoint,
	}
	if err := s.repo.Create(n); err != nil {
		return nil, err
	}
	return n, nil
}

// Update modifies a node by ID if owned by userID.
func (s *NodeService) Update(userID, id uint, req model.NodeRequest) (*model.Node, error) {
	n, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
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

// Delete removes a node by ID if owned by userID.
func (s *NodeService) Delete(userID, id uint) error {
	n, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// TxDetail 查询链上交易详情（节点须属于 userID）。
func (s *NodeService) TxDetail(userID uint, hash string, nodeID uint) (*model.TxDetail, error) {
	n, err := s.repo.GetByID(nodeID)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return nil, err
	}
	return txDetail(hash, n.Endpoint)
}
