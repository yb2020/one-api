package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/checkout/session"
	"github.com/stripe/stripe-go/v74/webhook"

	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/logger"
	"github.com/songquanpeng/one-api/model"
)

// StripeProvider implements PaymentProvider for Stripe
type StripeProvider struct {
	secretKey      string
	webhookSecret  string
	publishableKey string
}

// NewStripeProvider creates a new Stripe provider
func NewStripeProvider() *StripeProvider {
	return &StripeProvider{
		secretKey:      config.StripeSecretKey,
		webhookSecret:  config.StripeWebhookSecret,
		publishableKey: config.StripePublishableKey,
	}
}

// GetName returns the provider name
func (p *StripeProvider) GetName() string {
	return model.PaymentMethodStripe
}

// IsEnabled returns whether Stripe is enabled
func (p *StripeProvider) IsEnabled() bool {
	return config.StripeEnabled
}

// CreatePayment creates a Stripe checkout session
func (p *StripeProvider) CreatePayment(order *model.Order) (*PaymentResult, error) {
	if !p.IsEnabled() {
		return &PaymentResult{
			Success: false,
			Message: "Stripe payment is not enabled",
		}, nil
	}

	// Set Stripe API key
	stripe.Key = p.secretKey

	// Create checkout session params
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String("usd"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name:        stripe.String(fmt.Sprintf("One API Quota - $%.2f", order.Amount)),
						Description: stripe.String(fmt.Sprintf("Recharge %.2f USD to your One API account", order.Amount)),
					},
					UnitAmount: stripe.Int64(int64(order.Amount * 100)), // Convert to cents
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(fmt.Sprintf("%s/topup?success=true&trade_no=%s", config.ServerAddress, order.TradeNo)),
		CancelURL:  stripe.String(fmt.Sprintf("%s/topup?cancelled=true&trade_no=%s", config.ServerAddress, order.TradeNo)),
		ClientReferenceID: stripe.String(order.TradeNo),
	}

	// Add metadata as separate params
	params.AddMetadata("trade_no", order.TradeNo)
	params.AddMetadata("user_id", strconv.Itoa(order.UserId))
	params.AddMetadata("quota", strconv.FormatInt(order.Quota, 10))

	// Create the session
	s, err := session.New(params)
	if err != nil {
		logger.Errorf(context.Background(), "Failed to create Stripe checkout session: %v", err)
		return &PaymentResult{
			Success: false,
			Message: fmt.Sprintf("Failed to create payment session: %v", err),
		}, err
	}

	return &PaymentResult{
		Success:    true,
		Message:    "Payment session created",
		PaymentUrl: s.URL,
		TradeNo:    order.TradeNo,
		OutTradeNo: s.ID,
	}, nil
}

// HandleCallback handles Stripe webhook events
func (p *StripeProvider) HandleCallback(data []byte) (*CallbackResult, error) {
	if !p.IsEnabled() {
		return &CallbackResult{
			Success: false,
			Message: "Stripe payment is not enabled",
		}, nil
	}

	// Parse webhook event
	event, err := webhook.ConstructEvent(data, string(data), p.webhookSecret)
	if err != nil {
		logger.Errorf(context.Background(), "Failed to verify Stripe webhook signature: %v", err)
		return &CallbackResult{
			Success: false,
			Message: "Invalid webhook signature",
		}, err
	}

	// Handle the event
	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			return &CallbackResult{
				Success: false,
				Message: "Failed to parse session data",
			}, err
		}

		tradeNo := session.ClientReferenceID
		if tradeNo == "" {
			if session.Metadata != nil {
				tradeNo = session.Metadata["trade_no"]
			}
		}

		return &CallbackResult{
			Success:    true,
			TradeNo:    tradeNo,
			OutTradeNo: session.ID,
			Message:    "Payment completed",
		}, nil

	case "payment_intent.succeeded":
		var paymentIntent stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
			return &CallbackResult{
				Success: false,
				Message: "Failed to parse payment intent data",
			}, err
		}

		var tradeNo string
		if paymentIntent.Metadata != nil {
			tradeNo = paymentIntent.Metadata["trade_no"]
		}

		return &CallbackResult{
			Success:    true,
			TradeNo:    tradeNo,
			OutTradeNo: paymentIntent.ID,
			Message:    "Payment succeeded",
		}, nil

	default:
		logger.Infof(context.Background(), "Unhandled Stripe event type: %s", event.Type)
		return &CallbackResult{
			Success: false,
			Message: fmt.Sprintf("Unhandled event type: %s", event.Type),
		}, nil
	}
}

// HandleWebhook handles the HTTP webhook request from Stripe
func (p *StripeProvider) HandleWebhook(r *http.Request) (*CallbackResult, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	// Get the Stripe signature header
	signatureHeader := r.Header.Get("Stripe-Signature")
	if signatureHeader == "" {
		return &CallbackResult{
			Success: false,
			Message: "Missing Stripe signature header",
		}, nil
	}

	// Verify webhook signature and parse event
	event, err := webhook.ConstructEventWithOptions(body, signatureHeader, p.webhookSecret, webhook.ConstructEventOptions{
		IgnoreTolerance: false,
	})
	if err != nil {
		logger.Errorf(context.Background(), "Stripe webhook signature verification failed: %v", err)
		return &CallbackResult{
			Success: false,
			Message: "Webhook signature verification failed",
		}, err
	}

	return p.HandleCallback(event.Data.Raw)
}

// GetPublishableKey returns the Stripe publishable key for frontend
func (p *StripeProvider) GetPublishableKey() string {
	return p.publishableKey
}

func init() {
	// Initialize Stripe when package is loaded
	if config.StripeSecretKey != "" {
		stripe.Key = config.StripeSecretKey
	}
}
