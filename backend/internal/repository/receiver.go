package repository

import (
	"chain/backend/internal/model"

	"xorm.io/xorm"
)

// ReceiverRepository provides data access for receiver records.
type ReceiverRepository struct {
	engine *xorm.Engine
}

// NewReceiverRepository creates a ReceiverRepository.
func NewReceiverRepository(engine *xorm.Engine) *ReceiverRepository {
	return &ReceiverRepository{engine: engine}
}

// List returns a page of receivers matching the keyword, plus the total count.
func (r *ReceiverRepository) List(q PageQuery) ([]model.Receiver, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	total, err := r.engine.Where("`to` LIKE ?", filter).Count(new(model.Receiver))
	if err != nil {
		return nil, 0, err
	}
	var receivers []model.Receiver
	if err := r.engine.Where("`to` LIKE ?", filter).Desc("id").Limit(limit, offset).Find(&receivers); err != nil {
		return nil, 0, err
	}
	return receivers, total, nil
}

// Create inserts a new receiver record.
func (r *ReceiverRepository) Create(rc *model.Receiver) error {
	_, err := r.engine.Insert(rc)
	return err
}

// ExistsByAddress reports whether a receiver record with the address exists.
func (r *ReceiverRepository) ExistsByAddress(address string) (bool, error) {
	return r.engine.Where("`to` = ?", address).Exist(new(model.Receiver))
}

// Count returns the total number of receivers.
func (r *ReceiverRepository) Count() (int64, error) {
	return r.engine.Count(new(model.Receiver))
}
