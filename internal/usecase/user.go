package usecase

import (
	"errors"
	"time"

	"back-end/internal/domain"
	"back-end/internal/infrastructure/logger"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidUser  = errors.New("invalid user data")
)

type UserUsecase struct {
	repo domain.UserRepository
	log  *logger.Logger
}

func NewUserUsecase(repo domain.UserRepository, log *logger.Logger) *UserUsecase {
	return &UserUsecase{
		repo: repo,
		log:  log,
	}
}

func (u *UserUsecase) GetByID(id int64) (*domain.User, error) {
	user, err := u.repo.GetByID(id)
	if err != nil {
		u.log.Error("GetByID failed: %v", err)
		return nil, err
	}
	if user == nil {
		u.log.Warn("User not found: id=%d", id)
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (u *UserUsecase) GetAll() ([]*domain.User, error) {
	users, err := u.repo.GetAll()
	if err != nil {
		u.log.Error("GetAll failed: %v", err)
		return nil, err
	}
	return users, nil
}

func (u *UserUsecase) Create(user *domain.User) error {
	if user.Username == "" {
		return ErrInvalidUser
	}

	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	err := u.repo.Create(user)
	if err != nil {
		u.log.Error("Create user failed: %v", err)
	}
	return err
}
