package repository

import (
	"time"

	"chain/backend/internal/model"

	"xorm.io/xorm"
)

// UserRepository provides data access for users.
type UserRepository struct {
	engine *xorm.Engine
}

// NewUserRepository creates a UserRepository.
func NewUserRepository(engine *xorm.Engine) *UserRepository {
	return &UserRepository{engine: engine}
}

// List returns a page of users matching the keyword, plus the total count.
func (r *UserRepository) List(q PageQuery) ([]model.User, int64, error) {
	offset, limit := q.normalize()
	filter := "%" + q.Keyword + "%"
	total, err := r.engine.Where("username LIKE ?", filter).Count(new(model.User))
	if err != nil {
		return nil, 0, err
	}
	var users []model.User
	if err := r.engine.Where("username LIKE ?", filter).Desc("id").Limit(limit, offset).Find(&users); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetByID returns the user with the given ID.
func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	u := new(model.User)
	has, err := r.engine.ID(id).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return u, nil
}

// GetByUsername returns the user with the given username.
func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	u := new(model.User)
	has, err := r.engine.Where("username = ?", username).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrNotFound
	}
	return u, nil
}

// Create inserts a new user.
func (r *UserRepository) Create(u *model.User) error {
	_, err := r.engine.Insert(u)
	return err
}

// Update saves all columns of the user.
func (r *UserRepository) Update(u *model.User) error {
	_, err := r.engine.ID(u.ID).AllCols().Update(u)
	return err
}

// Delete removes the user with the given ID.
func (r *UserRepository) Delete(id uint) error {
	n, err := r.engine.ID(id).Delete(new(model.User))
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateLastLogin records the latest login time.
func (r *UserRepository) UpdateLastLogin(id uint, t time.Time) error {
	_, err := r.engine.ID(id).Cols("last_login_at").Update(&model.User{LastLoginAt: &t})
	return err
}

// Count returns the total number of users.
func (r *UserRepository) Count() (int64, error) {
	return r.engine.Count(new(model.User))
}
