package service

import (
	"chain/backend/internal/model"
	"chain/backend/internal/repository"

	"github.com/ethereum/go-ethereum/common"
)

// TransferService implements transfer-record and on-chain transfer logic.
type TransferService struct {
	repo      *repository.TransferRepository
	wallets   *repository.WalletRepository
	nodes     *repository.NodeRepository
	receivers *repository.ReceiverRepository
}

// NewTransferService creates a TransferService.
func NewTransferService(
	repo *repository.TransferRepository,
	wallets *repository.WalletRepository,
	nodes *repository.NodeRepository,
	receivers *repository.ReceiverRepository,
) *TransferService {
	return &TransferService{repo: repo, wallets: wallets, nodes: nodes, receivers: receivers}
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

// Send 发起真实上链转账：解密发送者钱包 -> 签名广播 -> 写入转账记录，
// 接收地址不存在于接收者记录时自动新增。返回带交易哈希的转账记录。
func (s *TransferService) Send(req model.SendTransferRequest) (*model.Transfer, error) {
	w, err := s.wallets.GetByID(req.WalletID)
	if err != nil {
		return nil, err
	}
	n, err := s.nodes.GetByID(req.NodeID)
	if err != nil {
		return nil, err
	}

	txHash, wei, err := sendOnChain(w.Keystore, req.Password, req.To, req.Value, n.Endpoint)
	if err != nil {
		return nil, err
	}

	toAddr := common.HexToAddress(req.To).Hex()
	t := &model.Transfer{
		From:      w.Address,
		To:        toAddr,
		Value:     wei.String(), // 以 wei 记录，避免精度丢失
		ChainName: n.ChainName,
		TxHash:    txHash,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}

	// 接收者记录：不存在则新增（尽力而为，失败不影响转账结果）
	exists, err := s.receivers.ExistsByAddress(toAddr)
	if err == nil && !exists {
		_ = s.receivers.Create(&model.Receiver{To: toAddr})
	}
	return t, nil
}
