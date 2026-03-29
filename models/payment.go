package models

import (
	"time"

	"gorm.io/gorm"
)

type Payment struct {
	ID                string         `gorm:"primaryKey" json:"id"`
	Amount            int64          `json:"amount"`
	Currency          string         `json:"currency"`
	Status            string         `json:"status"`
	StripePaymentID   string         `gorm:"uniqueIndex" json:"stripe_payment_id"`
	CustomerEmail     string         `json:"customer_email,omitempty"`
	Description       string         `json:"description,omitempty"`
	PaymentMethodType string         `json:"payment_method_type,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

type CreatePaymentRequest struct {
	Amount        int64  `json:"amount" binding:"required,min=1"`
	Currency      string `json:"currency" binding:"required"`
	CustomerEmail string `json:"customer_email,omitempty"`
	Description   string `json:"description,omitempty"`
}

type PaymentResponse struct {
	ID              string `json:"id"`
	ClientSecret    string `json:"client_secret"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	Status          string `json:"status"`
	StripePaymentID string `json:"stripe_payment_id"`
}

type PaymentListResponse struct {
	Payments []Payment `json:"payments"`
	Total    int64     `json:"total"`
}
