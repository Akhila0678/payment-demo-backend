package api

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	"github.com/Akhila0678/payment-demo-backend/config"
	"github.com/Akhila0678/payment-demo-backend/models"
	"gorm.io/gorm"
)

type PaymentHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewPaymentHandler(db *gorm.DB, cfg *config.Config) *PaymentHandler {
	// Set Stripe API key
	stripe.Key = cfg.StripeKey
	return &PaymentHandler{
		db:  db,
		cfg: cfg,
	}
}

func (h *PaymentHandler) CreatePaymentIntent(c *gin.Context) {
	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create Stripe payment intent
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(req.Amount),
		Currency: stripe.String(req.Currency),
	}

	if req.CustomerEmail != "" {
		params.ReceiptEmail = stripe.String(req.CustomerEmail)
	}

	if req.Description != "" {
		params.Description = stripe.String(req.Description)
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		log.Printf("Error creating payment intent: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment intent"})
		return
	}

	// Save to database
	payment := models.Payment{
		ID:              uuid.New().String(),
		Amount:          req.Amount,
		Currency:        req.Currency,
		Status:          string(pi.Status),
		StripePaymentID: pi.ID,
		CustomerEmail:   req.CustomerEmail,
		Description:     req.Description,
	}

	if err := h.db.Create(&payment).Error; err != nil {
		log.Printf("Error saving payment to database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save payment"})
		return
	}

	// Return response
	response := models.PaymentResponse{
		ID:              payment.ID,
		ClientSecret:    pi.ClientSecret,
		Amount:          payment.Amount,
		Currency:        payment.Currency,
		Status:          payment.Status,
		StripePaymentID: payment.StripePaymentID,
	}

	c.JSON(http.StatusCreated, response)
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	id := c.Param("id")

	var payment models.Payment
	if err := h.db.Where("id = ?", id).First(&payment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve payment"})
		return
	}

	c.JSON(http.StatusOK, payment)
}

func (h *PaymentHandler) ListPayments(c *gin.Context) {
	var payments []models.Payment
	var total int64

	// Get total count
	h.db.Model(&models.Payment{}).Count(&total)

	// Get payments with pagination (default: latest 50)
	limit := 50
	offset := 0

	if err := h.db.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&payments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve payments"})
		return
	}

	response := models.PaymentListResponse{
		Payments: payments,
		Total:    total,
	}

	c.JSON(http.StatusOK, response)
}
