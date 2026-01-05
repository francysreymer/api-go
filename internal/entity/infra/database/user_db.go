package database

import (
	"github.com/francysreymer/api-go/internal/entity"
	"gorm.io/gorm"
)

type User struct {
	DB *gorm.DB
}

func NewUser(db *gorm.DB) *User {
	return &User{DB: db}
}

func (u *User) FindAll(page, limit int, sort string) ([]entity.User, error) {
	var users []entity.User
	if err := u.DB.Limit(limit).Offset(page).Order(sort).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (u *User) FindById(id string) (*entity.User, error) {
	var user entity.User
	err := u.DB.First(&user, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *User) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	if err := u.DB.First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *User) Create(user *entity.User) error {
	return u.DB.Create(user).Error
}