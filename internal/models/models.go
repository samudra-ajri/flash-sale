package models

import "time"

type Coupon struct {
	ID              int       `json:"-" db:"id"`
	Name            string    `json:"name" binding:"required" db:"name"`
	Amount          int       `json:"amount" binding:"required,min=1" db:"amount"`
	RemainingAmount int       `json:"remaining_amount" db:"remaining_amount"`
	ClaimedBy       []string  `json:"claimed_by"`
	CreatedAt       time.Time `json:"-" db:"created_at"`
}

type Claim struct {
	ID         int       `json:"id" db:"id"`
	UserID     string    `json:"user_id" binding:"required" db:"user_id"`
	CouponName string    `json:"coupon_name" binding:"required" db:"coupon_name"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type ClaimRequest struct {
	UserID     string `json:"user_id" binding:"required"`
	CouponName string `json:"coupon_name" binding:"required"`
}
