package service

import (
	"crypto/ecdsa"
	"errors"
	"strings"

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

// ensureOwner 校验记录归属；非本人的记录按不存在处理（避免暴露数据存在性）。
func ensureOwner(ownerID, userID uint) error {
	if ownerID != userID {
		return repository.ErrNotFound
	}
	return nil
}

// List returns a page of wallets owned by userID.
func (s *WalletService) List(userID uint, q repository.PageQuery) ([]model.Wallet, int64, error) {
	return s.repo.List(userID, q)
}

// Get returns a wallet by ID if owned by userID.
func (s *WalletService) Get(userID, id uint) (*model.Wallet, error) {
	w, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(w.UserID, userID); err != nil {
		return nil, err
	}
	return w, nil
}

// Create adds a wallet owned by userID.
func (s *WalletService) Create(userID uint, req model.WalletRequest) (*model.Wallet, error) {
	w := &model.Wallet{
		UserID:   userID,
		Name:     req.Name,
		Address:  req.Address,
		Keystore: req.Keystore,
	}
	if err := s.repo.Create(w); err != nil {
		return nil, err
	}
	return w, nil
}

// parsePrivateKey 解析用户输入的私钥字符串（兼容 0x 前缀与首尾空白）。
func parsePrivateKey(s string) (*ecdsa.PrivateKey, error) {
	hexKey := strings.TrimSpace(s)
	hexKey = strings.TrimPrefix(strings.TrimPrefix(hexKey, "0x"), "0X")
	hexKey = strings.TrimSpace(hexKey)
	if hexKey == "" {
		return nil, errors.New("请输入私钥")
	}
	pk, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		return nil, errors.New("私钥格式不正确：应为 64 位十六进制字符（可带 0x 前缀）")
	}
	return pk, nil
}

// Generate 生成新钱包（Ethereum 格式）：随机私钥 -> keystore（用户密码加密）-> 落库。
func (s *WalletService) Generate(userID uint, req model.GenerateWalletRequest) (*model.Wallet, error) {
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
		UserID:   userID,
		Name:     req.Name,
		Address:  addr.Hex(), // EIP-55 校验和格式
		Keystore: string(data),
	}
	if err := s.repo.Create(w); err != nil {
		return nil, err
	}
	return w, nil
}

// ImportPrivateKey 导入私钥钱包：解析私钥 -> 推导地址（拒绝重复导入）-> keystore（密码加密）-> 落库。
func (s *WalletService) ImportPrivateKey(userID uint, req model.ImportPrivateKeyRequest) (*model.Wallet, error) {
	if len(req.Password) < 8 {
		return nil, errors.New("密码长度至少 8 位")
	}
	pk, err := parsePrivateKey(req.PrivateKey)
	if err != nil {
		return nil, err
	}
	addr := crypto.PubkeyToAddress(pk.PublicKey)
	if _, err := s.repo.GetByAddress(userID, addr.Hex()); err == nil {
		return nil, errors.New("该地址已存在于钱包列表，请勿重复导入")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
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
		UserID:   userID,
		Name:     req.Name,
		Address:  addr.Hex(), // EIP-55 校验和格式
		Keystore: string(data),
	}
	if err := s.repo.Create(w); err != nil {
		return nil, err
	}
	return w, nil
}

// Update modifies a wallet by ID if owned by userID.
func (s *WalletService) Update(userID, id uint, req model.WalletRequest) (*model.Wallet, error) {
	w, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(w.UserID, userID); err != nil {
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

// Delete removes a wallet by ID if owned by userID.
func (s *WalletService) Delete(userID, id uint) error {
	w, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if err := ensureOwner(w.UserID, userID); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// Balance 查询钱包在指定节点上的原生币余额，返回 ETH 数量字符串。
func (s *WalletService) Balance(userID, walletID, nodeID uint) (string, error) {
	w, err := s.repo.GetByID(walletID)
	if err != nil {
		return "", err
	}
	if err := ensureOwner(w.UserID, userID); err != nil {
		return "", err
	}
	n, err := s.nodes.GetByID(nodeID)
	if err != nil {
		return "", err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return "", err
	}
	return chainBalance(w.Address, n.Endpoint)
}

// BalanceByAddress 查询任意地址在指定节点上的原生币余额。
func (s *WalletService) BalanceByAddress(userID uint, address string, nodeID uint) (string, error) {
	n, err := s.nodes.GetByID(nodeID)
	if err != nil {
		return "", err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return "", err
	}
	return chainBalance(address, n.Endpoint)
}
