package repository

import (
	"deNetTest/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetLeaderboard(limit int) ([]model.User, error) {
	var users []model.User
	err := r.db.Order("balance DESC").Limit(limit).Find(&users).Error
	return users, err
}

func (r *UserRepository) CompleteTask(userID uint, amount int64) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("balance", gorm.Expr("balance + ?", amount)).Error
}

func (r *UserRepository) SetReferrer(userID uint, referrerID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("referrer_id", referrerID).Error
}

func (r *UserRepository) GetUserByReferralCode(code string) (*model.User, error) {
	var user model.User
	err := r.db.Where("referral_code = ?", code).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) ExistsByID(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
