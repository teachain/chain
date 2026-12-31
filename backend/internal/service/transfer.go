package service

import (
	"context"
	"log"
	"time"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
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

// List returns a page of transfers owned by userID.
func (s *TransferService) List(userID uint, q repository.PageQuery) ([]model.Transfer, int64, error) {
	return s.repo.List(userID, q)
}

// Create inserts a new transfer record (手动录入，无链上交易).
func (s *TransferService) Create(userID uint, req model.TransferRequest) (*model.Transfer, error) {
	t := &model.Transfer{
		UserID:    userID,
		From:      req.From,
		To:        req.To,
		Value:     req.Value,
		ChainName: req.ChainName,
		Status:    model.TransferStatusManual,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Send 发起真实上链转账：解密发送者钱包 -> 签名广播 -> 记录转账（含发起时间），
// 后台异步跟踪确认并回填上链时间与确认耗时；接收地址自动记入接收者记录。
// 钱包与节点必须属于 userID，校验在访问链上之前完成。
func (s *TransferService) Send(userID uint, req model.SendTransferRequest) (*model.Transfer, error) {
	w, err := s.wallets.GetByID(req.WalletID)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(w.UserID, userID); err != nil {
		return nil, err
	}
	n, err := s.nodes.GetByID(req.NodeID)
	if err != nil {
		return nil, err
	}
	if err := ensureOwner(n.UserID, userID); err != nil {
		return nil, err
	}

	txHash, wei, err := sendOnChain(w.Keystore, req.Password, req.To, req.Value, n.Endpoint)
	if err != nil {
		return nil, err
	}

	toAddr := common.HexToAddress(req.To).Hex()
	sentAt := time.Now()
	t := &model.Transfer{
		From:      w.Address,
		To:        toAddr,
		Value:     wei.String(), // 以 wei 记录，避免精度丢失
		ChainName: n.ChainName,
		TxHash:    txHash,
		Status:    model.TransferStatusPending,
		SentAt:    &sentAt,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}

	// 后台轮询回执，回填确认状态与时间
	go s.watchConfirm(t.ID, n.Endpoint, txHash, sentAt)

	// 接收者记录：不存在则新增（尽力而为，失败不影响转账结果）
	exists, err := s.receivers.ExistsByAddress(toAddr)
	if err == nil && !exists {
		_ = s.receivers.Create(&model.Receiver{To: toAddr})
	}
	return t, nil
}

// watchInterval 轮询回执间隔
const watchInterval = 5 * time.Second

// watchTimeout 单笔交易确认跟踪上限
const watchTimeout = 10 * time.Minute

// watchConfirm 轮询交易回执直到上链，回填状态、上链时间（区块时间戳）与确认耗时。
func (s *TransferService) watchConfirm(id uint, endpoint, txHash string, sentAt time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), watchTimeout)
	defer cancel()

	client, err := ethclient.DialContext(ctx, endpoint)
	if err != nil {
		log.Printf("[transfer] watch #%d: dial: %v", id, err)
		return
	}
	hash := common.HexToHash(txHash)

	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			receipt, err := client.TransactionReceipt(ctx, hash)
			if err != nil || receipt == nil {
				continue // 尚未上链，继续等待
			}

			// 区块时间戳作为上链时间；取不到时以当前时间兜底
			confirmedAt := time.Now()
			if receipt.BlockNumber != nil {
				if block, berr := client.BlockByNumber(ctx, receipt.BlockNumber); berr == nil {
					confirmedAt = time.Unix(int64(block.Time()), 0)
				}
			}
			duration := int64(confirmedAt.Sub(sentAt).Seconds())
			if duration < 0 {
				duration = 0
			}
			status := model.TransferStatusConfirmed
			if receipt.Status == 0 {
				status = model.TransferStatusFailed
			}

			if uerr := s.repo.UpdateConfirm(id, status, confirmedAt, duration); uerr != nil {
				log.Printf("[transfer] watch #%d: update: %v", id, uerr)
				return
			}
			blockNum := uint64(0)
			if receipt.BlockNumber != nil {
				blockNum = receipt.BlockNumber.Uint64()
			}
			log.Printf("[transfer] #%d confirmed: status=%s block=%d duration=%ds", id, status, blockNum, duration)
			return
		}
	}
}

// ResumePending 服务重启后继续跟踪未确认的转账。
func (s *TransferService) ResumePending() {
	pending, err := s.repo.ListPending()
	if err != nil {
		return
	}
	resumed := 0
	for _, t := range pending {
		if t.TxHash == "" || t.SentAt == nil {
			continue
		}
		n, err := s.nodes.GetByChainName(t.ChainName)
		if err != nil {
			continue
		}
		go s.watchConfirm(t.ID, n.Endpoint, t.TxHash, *t.SentAt)
		resumed++
	}
	if resumed > 0 {
		log.Printf("[transfer] resumed watching %d pending transfers", resumed)
	}
}
