package repository

import (
	"chain/backend/internal/model"

	"xorm.io/xorm"
)

// TransferRepository provides data access for transfer records.
type TransferRepository struct {
	engine *xorm.Engine
}

// NewTransferRepository creates a TransferRepository.
func NewTransferRepository(engine *xorm.Engine) *TransferRepository {
	return &TransferRepository{engine: engine}
}

// List returns a page of transfers matching the keyword, plus the total count.
func (r *TransferRepository) List(q PageQuery) ([]model.Transfer, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	total, err := r.engine.
		Where("`from` LIKE ? OR `to` LIKE ? OR chain_name LIKE ?", filter, filter, filter).
		Count(new(model.Transfer))
	if err != nil {
		return nil, 0, err
	}
	var transfers []model.Transfer
	if err := r.engine.
		Where("`from` LIKE ? OR `to` LIKE ? OR chain_name LIKE ?", filter, filter, filter).
		Desc("id").Limit(limit, offset).Find(&transfers); err != nil {
		return nil, 0, err
	}
	return transfers, total, nil
}

// Create inserts a new transfer record.
func (r *TransferRepository) Create(t *model.Transfer) error {
	_, err := r.engine.Insert(t)
	return err
}

// Count returns the total number of transfers.
func (r *TransferRepository) Count() (int64, error) {
	return r.engine.Count(new(model.Transfer))
}
