package repository

import (
	"chain/backend/internal/model"

	"strings"

	"xorm.io/xorm"
)

// WalletRepository provides data access for wallets.
type WalletRepository struct {
	engine *xorm.Engine
}

// NewWalletRepository creates a WalletRepository.
func NewWalletRepository(engine *xorm.Engine) *WalletRepository {
	return &WalletRepository{engine: engine}
}

// List returns a page of wallets owned by userID, matching the keyword.
func (r *WalletRepository) List(userID uint, q PageQuery) ([]model.Wallet, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	scope := r.engine.Where("user_id = ? AND (name LIKE ? OR address LIKE ?)", userID, filter, filter)
	total, err := scope.Count(new(model.Wallet))
	if err != nil {
		return nil, 0, err
	}
	var wallets []model.Wallet
	if err := scope.Desc("id").Limit(limit, offset).Find(&wallets); err != nil {
		return nil, 0, err
	}
	return wallets, total, nil
}

// GetByID returns the wallet with the given ID.
func (r *WalletRepository) GetByID(id uint) (*model.Wallet, error) {
	w := new(model.Wallet)
	has, err := r.engine.ID(id).Get(w)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return w, nil
}

// GetByAddress returns the wallet with the given address owned by userID（地址不区分大小写比较）.
func (r *WalletRepository) GetByAddress(userID uint, address string) (*model.Wallet, error) {
	w := new(model.Wallet)
	has, err := r.engine.Where("user_id = ? AND LOWER(address) = ?", userID, strings.ToLower(address)).Get(w)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return w, nil
}

// Create inserts a new wallet.
func (r *WalletRepository) Create(w *model.Wallet) error {
	_, err := r.engine.Insert(w)
	return err
}

// Update saves all columns of the wallet.
func (r *WalletRepository) Update(w *model.Wallet) error {
	_, err := r.engine.ID(w.ID).AllCols().Update(w)
	return err
}

// Delete removes the wallet with the given ID.
func (r *WalletRepository) Delete(id uint) error {
	n, err := r.engine.ID(id).Delete(new(model.Wallet))
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Count returns the number of wallets owned by userID.
func (r *WalletRepository) Count(userID uint) (int64, error) {
	return r.engine.Where("user_id = ?", userID).Count(new(model.Wallet))
}
