package api

import (
	"github.com/gin-gonic/gin"
	"github.com/Akhila0678/payment-demo-backend/config"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB, cfg *config.Config) {
	api := router.Group("/api/v1")

	// Payment routes
	paymentHandler := NewPaymentHandler(db, cfg)
	payments := api.Group("/payments")
	{
		payments.POST("/create-intent", paymentHandler.CreatePaymentIntent)
		payments.GET("/:id", paymentHandler.GetPayment)
		payments.GET("", paymentHandler.ListPayments)
	}

	// Webhook routes
	webhookHandler := NewWebhookHandler(db, cfg)
	webhooks := api.Group("/webhooks")
	{
		webhooks.POST("/stripe", webhookHandler.HandleStripeWebhook)
	}
}
