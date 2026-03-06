package user

import (
	"fmt"

	"gorm.io/gorm"
)

type IUserRepository interface {
	Create(user *User) error
	Get(id string) (*User, error)
	GetByLogin(login string) (*User, error)
	List(filter *FilterUserDto) ([]User, error)
	Update(user *User) error
	Delete(id string) error
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Get(id string) (*User, error) {
	var user User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByLogin(login string) (*User, error) {
	var user User
	if err := r.db.Where("login = ?", login).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) List(filter *FilterUserDto) ([]User, error) {
	var users []User
	query := r.db.Model(&User{})

	if filter.SearchField != "" && filter.SearchValue != "" {
		query = query.Where(fmt.Sprintf("%s = ?", filter.SearchField), filter.SearchValue)
	}

	if filter.SortField != "" {
		query = query.Order(fmt.Sprintf("%s %s", filter.SortField, filter.SortDir))
	}

	offset := (filter.Page - 1) * filter.PageSize
	query = query.Offset(offset).Limit(filter.PageSize)

	if err := query.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id string) error {
	return r.db.Delete(&User{}, id).Error
}
