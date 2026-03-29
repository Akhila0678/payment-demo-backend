package api

import (
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/webhook"
	"github.com/Akhila0678/payment-demo-backend/config"
	"github.com/Akhila0678/payment-demo-backend/models"
	"gorm.io/gorm"
)

type WebhookHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewWebhookHandler(db *gorm.DB, cfg *config.Config) *WebhookHandler {
	return &WebhookHandler{
		db:  db,
		cfg: cfg,
	}
}

func (h *WebhookHandler) HandleStripeWebhook(c *gin.Context) {
	const MaxBodyBytes = int64(65536)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)

	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Error reading request body"})
		return
	}

	// Verify webhook signature
	event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), h.cfg.WebhookSecret)
	if err != nil {
		log.Printf("Error verifying webhook signature: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature"})
		return
	}

	// Handle the event
	switch event.Type {
	case "payment_intent.succeeded":
		var paymentIntent stripe.PaymentIntent
		if err := event.Data.Object.UnmarshalJSON(&paymentIntent); err != nil {
			log.Printf("Error parsing webhook JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error parsing webhook"})
			return
		}

		// Update payment status in database
		if err := h.updatePaymentStatus(paymentIntent.ID, "succeeded"); err != nil {
			log.Printf("Error updating payment status: %v", err)
		}

		log.Printf("Payment intent succeeded: %s", paymentIntent.ID)

	case "payment_intent.payment_failed":
		var paymentIntent stripe.PaymentIntent
		if err := event.Data.Object.UnmarshalJSON(&paymentIntent); err != nil {
			log.Printf("Error parsing webhook JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error parsing webhook"})
			return
		}

		// Update payment status in database
		if err := h.updatePaymentStatus(paymentIntent.ID, "failed"); err != nil {
			log.Printf("Error updating payment status: %v", err)
		}

		log.Printf("Payment intent failed: %s", paymentIntent.ID)

	case "payment_intent.canceled":
		var paymentIntent stripe.PaymentIntent
		if err := event.Data.Object.UnmarshalJSON(&paymentIntent); err != nil {
			log.Printf("Error parsing webhook JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error parsing webhook"})
			return
		}

		// Update payment status in database
		if err := h.updatePaymentStatus(paymentIntent.ID, "canceled"); err != nil {
			log.Printf("Error updating payment status: %v", err)
		}

		log.Printf("Payment intent canceled: %s", paymentIntent.ID)

	default:
		log.Printf("Unhandled event type: %s", event.Type)
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *WebhookHandler) updatePaymentStatus(stripePaymentID, status string) error {
	return h.db.Model(&models.Payment{}).
		Where("stripe_payment_id = ?", stripePaymentID).
		Update("status", status).Error
}
