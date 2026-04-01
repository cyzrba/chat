package service

import (
	"chat/internal/model"
	"chat/internal/repository"
	"chat/pkg/common/util"
	"chat/pkg/errors"

	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userService struct {
	repo *repository.UserRepo
}

var UserService = &userService{
	repo: repository.NewUserRepo(),
}

func (u *userService) Register(user *model.User) error {
	existingUser, err := u.repo.GetByUsername(user.Username)

	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == nil && existingUser.Id > 0 {
		return errors.New("user already exists")
	}
	hashedPassword,err := util.Encrypt(user.Password)
	if err != nil {
		return errors.New("password encryption failed")
	}
	user.Password = hashedPassword
	user.Uuid = uuid.New().String()
	user.CreateAt = time.Now()
	user.DeleteAt = 0

	err = u.repo.Create(user) 
	if err != nil {
		return err
	}

	return nil 
}

func (u *userService) Login(user *model.User) (bool, error) {
	queryUser,err := u.repo.GetByUsername(user.Username)
	if err != nil {
		
		return false, errors.New("login find user err")
	}
	if !util.Verify(user.Password,queryUser.Password) {
		
		return false, nil
	}
	user.Uuid = queryUser.Uuid
	return true, nil
}

func (u *userService) Update(user *model.User) error {
	queryUser,err := u.repo.GetById(user.Id)
	if err != nil {
		return err
	}
	if user.Password != "" { 
		hashedPassword,err := util.Encrypt(user.Password)
		if err != nil {
			return err
		}
		queryUser.Password = hashedPassword
	}
	if user.Nickname != "" {
        queryUser.Nickname = user.Nickname
    }
    if user.Email != "" {
        queryUser.Email = user.Email
    }
	err = u.repo.Update(queryUser)
	if err != nil {
		return err
	}
	return nil


}