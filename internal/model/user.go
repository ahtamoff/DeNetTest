package model

type User struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	Username     string `json:"username"`
	Balance      int64  `json:"balance"`
	ReferralCode string `json:"referral_code"`
	ReferrerID   *uint  `json:"referrer_id"`
}
