package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"
)

// WalletService implements wallet business logic.
type WalletService struct {
	repo  *repository.WalletRepository
	nodes *repository.NodeRepository
}

// NewWalletService creates a WalletService.
func NewWalletService(repo *repository.WalletRepository, nodes *repository.NodeRepository) *WalletService {
	return &WalletService{repo: repo, nodes: nodes}
}

// List returns a page of wallets.
func (s *WalletService) List(q repository.PageQuery) ([]model.Wallet, int64, error) {
	return s.repo.List(q)
}

// Get returns a wallet by ID.
func (s *WalletService) Get(id uint) (*model.Wallet, error) {
	return s.repo.GetByID(id)
}

// Create adds a wallet.
func (s *WalletService) Create(req model.WalletRequest) (*model.Wallet, error) {
	w := &model.Wallet{
		Name:     req.Name,
		Address:  req.Address,
		Keystore: req.Keystore,
	}
	if err := s.repo.Create(w); err != nil {
		return nil, err
	}
	return w, nil
}

// Update modifies a wallet by ID.
func (s *WalletService) Update(id uint, req model.WalletRequest) (*model.Wallet, error) {
	w, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	w.Name = req.Name
	w.Address = req.Address
	w.Keystore = req.Keystore
	if err := s.repo.Update(w); err != nil {
		return nil, err
	}
	return w, nil
}

// Delete removes a wallet by ID.
func (s *WalletService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// Balance 查询钱包在指定节点上的原生币余额，返回 ETH 数量字符串。
func (s *WalletService) Balance(walletID, nodeID uint) (string, error) {
	w, err := s.repo.GetByID(walletID)
	if err != nil {
		return "", err
	}
	n, err := s.nodes.GetByID(nodeID)
	if err != nil {
		return "", err
	}
	return chainBalance(w.Address, n.Endpoint)
}
