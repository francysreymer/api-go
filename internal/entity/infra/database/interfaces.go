package database

import "github.com/francysreymer/api-go/internal/entity"

type ProductInterface interface {
	FindAll(page, limit int, sort string) ([]entity.Product, error)
	FindById(id string) (*entity.Product, error)
	Create(product *entity.Product) error
	Update(product *entity.Product) error
	Delete(id string) error
}

type UserInterface interface {
	FindAll(page, limit int, sort string) ([]entity.User, error)
	FindById(id string) (*entity.User, error)
	FindByEmail(email string) (*entity.User, error)
	Create(user *entity.User) error
}