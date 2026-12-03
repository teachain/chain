package repository

import (
	"chain/backend/internal/model"

	"xorm.io/xorm"
)

// NodeRepository provides data access for chain nodes.
type NodeRepository struct {
	engine *xorm.Engine
}

// NewNodeRepository creates a NodeRepository.
func NewNodeRepository(engine *xorm.Engine) *NodeRepository {
	return &NodeRepository{engine: engine}
}

// List returns a page of nodes matching the keyword, plus the total count.
func (r *NodeRepository) List(q PageQuery) ([]model.Node, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	total, err := r.engine.
		Where("chain_id LIKE ? OR chain_name LIKE ? OR endpoint LIKE ?", filter, filter, filter).
		Count(new(model.Node))
	if err != nil {
		return nil, 0, err
	}
	var nodes []model.Node
	if err := r.engine.
		Where("chain_id LIKE ? OR chain_name LIKE ? OR endpoint LIKE ?", filter, filter, filter).
		Desc("id").Limit(limit, offset).Find(&nodes); err != nil {
		return nil, 0, err
	}
	return nodes, total, nil
}

// GetByID returns the node with the given ID.
func (r *NodeRepository) GetByID(id uint) (*model.Node, error) {
	n := new(model.Node)
	has, err := r.engine.ID(id).Get(n)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return n, nil
}

// GetByChainName returns the first node with the given chain name.
func (r *NodeRepository) GetByChainName(name string) (*model.Node, error) {
	n := new(model.Node)
	has, err := r.engine.Where("chain_name = ?", name).Get(n)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return n, nil
}

// Create inserts a new node.
func (r *NodeRepository) Create(n *model.Node) error {
	_, err := r.engine.Insert(n)
	return err
}

// Update saves all columns of the node.
func (r *NodeRepository) Update(n *model.Node) error {
	_, err := r.engine.ID(n.ID).AllCols().Update(n)
	return err
}

// Delete removes the node with the given ID.
func (r *NodeRepository) Delete(id uint) error {
	n, err := r.engine.ID(id).Delete(new(model.Node))
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Count returns the total number of nodes.
func (r *NodeRepository) Count() (int64, error) {
	return r.engine.Count(new(model.Node))
}
