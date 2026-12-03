// Package repository implements data access with XORM.
package repository

import (
	"errors"

	"xorm.io/xorm"
)

// ErrNotFound is returned when a queried record does not exist.
var ErrNotFound = errors.New("record not found")

// PageQuery holds pagination and keyword filter parameters.
type PageQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

// normalize bounds the query into safe defaults and returns (offset, limit).
func (q PageQuery) normalize() (offset, limit int) {
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit = q.PageSize
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return (page - 1) * limit, limit
}

// Repositories aggregates all repositories on one engine.
type Repositories struct {
	Users     *UserRepository
	Wallets   *WalletRepository
	Nodes     *NodeRepository
	Transfers *TransferRepository
	Receivers *ReceiverRepository
}

// NewRepositories wires all repositories on the given engine.
func NewRepositories(engine *xorm.Engine) *Repositories {
	return &Repositories{
		Users:     NewUserRepository(engine),
		Wallets:   NewWalletRepository(engine),
		Nodes:     NewNodeRepository(engine),
		Transfers: NewTransferRepository(engine),
		Receivers: NewReceiverRepository(engine),
	}
}
