package service

import (
	"deNetTest/internal/model"
	"errors"
)

type UserRepository interface {
	GetUserByID(id uint) (*model.User, error)
	GetLeaderboard(limit int) ([]model.User, error)
	CompleteTask(userID uint, amount int64) error
	SetReferrer(userID uint, referrerID uint) error
	GetUserByReferralCode(code string) (*model.User, error)
	ExistsByID(id uint) (bool, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserStatus(id uint) (*model.User, error) {
	return s.repo.GetUserByID(id)
}

func (s *UserService) GetLeaderboard(limit int) ([]model.User, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetLeaderboard(limit)
}

func (s *UserService) CompleteTask(id uint) error {
	return s.repo.CompleteTask(id, 100)
}

func (s *UserService) SetReferrer(userID uint, referrerCode string) error {
	referrer, err := s.repo.GetUserByReferralCode(referrerCode)
	if err != nil {
		return errors.New("referrer not found")
	}

	if referrer.ID == userID {
		return errors.New("cannot refer yourself")
	}

	exists, err := s.repo.ExistsByID(userID)
	if err != nil || !exists {
		return errors.New("user not found")
	}

	return s.repo.SetReferrer(userID, referrer.ID)
}
