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

// List returns a page of wallets matching the keyword, plus the total count.
func (r *WalletRepository) List(q PageQuery) ([]model.Wallet, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	total, err := r.engine.Where("name LIKE ? OR address LIKE ?", filter, filter).Count(new(model.Wallet))
	if err != nil {
		return nil, 0, err
	}
	var wallets []model.Wallet
	if err := r.engine.Where("name LIKE ? OR address LIKE ?", filter, filter).Desc("id").Limit(limit, offset).Find(&wallets); err != nil {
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

// GetByAddress returns the wallet with the given address（地址不区分大小写比较）.
func (r *WalletRepository) GetByAddress(address string) (*model.Wallet, error) {
	w := new(model.Wallet)
	has, err := r.engine.Where("LOWER(address) = ?", strings.ToLower(address)).Get(w)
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

// Count returns the total number of wallets.
func (r *WalletRepository) Count() (int64, error) {
	return r.engine.Count(new(model.Wallet))
}
