package repository

import (
	"chat/internal/model"
	"chat/pkg/pool"

	"gorm.io/gorm"
)

type UserRepo struct {
	db  *gorm.DB
}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) GetByUsername(username string) (*model.User, error) {
	db := pool.GetDB()
	var user model.User
	err := db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *UserRepo) GetById(id int32) (*model.User, error) {
	db := pool.GetDB()
	var user model.User
	err := db.Where("id = ?", id).First(&user).Error
	return &user, err
}

func (r *UserRepo) Create(user *model.User) error {
	db := pool.GetDB()
	return db.Create(user).Error
}

func (r *UserRepo) Update(queryUser *model.User) error {
	db := pool.GetDB()
	return db.Save(queryUser).Error
}