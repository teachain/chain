package service

import (
	"errors"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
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

// Generate 生成新钱包（Ethereum 格式）：随机私钥 -> keystore（用户密码加密）-> 落库。
func (s *WalletService) Generate(req model.GenerateWalletRequest) (*model.Wallet, error) {
	if len(req.Password) < 8 {
		return nil, errors.New("密码长度至少 8 位")
	}
	pk, err := crypto.GenerateKey()
	if err != nil {
		return nil, errors.New("生成私钥失败：" + err.Error())
	}
	addr := crypto.PubkeyToAddress(pk.PublicKey)
	data, err := keystore.EncryptKey(
		&keystore.Key{Address: addr, PrivateKey: pk},
		req.Password,
		keystore.StandardScryptN,
		keystore.StandardScryptP,
	)
	if err != nil {
		return nil, errors.New("加密 keystore 失败：" + err.Error())
	}
	w := &model.Wallet{
		Name:     req.Name,
		Address:  addr.Hex(), // EIP-55 校验和格式
		Keystore: string(data),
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

// BalanceByAddress 查询任意地址在指定节点上的原生币余额。
func (s *WalletService) BalanceByAddress(address string, nodeID uint) (string, error) {
	n, err := s.nodes.GetByID(nodeID)
	if err != nil {
		return "", err
	}
	return chainBalance(address, n.Endpoint)
}
