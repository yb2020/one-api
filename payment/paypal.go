package payment

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/plutov/paypal/v4"

	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/logger"
	"github.com/songquanpeng/one-api/model"
)

// PayPalProvider implements PaymentProvider for PayPal
type PayPalProvider struct {
	clientID     string
	clientSecret string
	mode         string
	client       *paypal.Client
}

// NewPayPalProvider creates a new PayPal provider
func NewPayPalProvider() *PayPalProvider {
	p := &PayPalProvider{
		clientID:     config.PayPalClientId,
		clientSecret: config.PayPalClientSecret,
		mode:         config.PayPalMode,
	}

	// Initialize PayPal client if enabled
	if p.IsEnabled() {
		if err := p.initClient(); err != nil {
			logger.Errorf(context.Background(), "Failed to initialize PayPal client: %v", err)
		}
	}

	return p
}

// initClient initializes the PayPal client
func (p *PayPalProvider) initClient() error {
	var apiBase string
	if p.mode == "live" {
		apiBase = paypal.APIBaseLive
	} else {
		apiBase = paypal.APIBaseSandBox
	}

	client, err := paypal.NewClient(p.clientID, p.clientSecret, apiBase)
	if err != nil {
		return err
	}

	// Get access token
	_, err = client.GetAccessToken(context.Background())
	if err != nil {
		return err
	}

	p.client = client
	return nil
}

// GetName returns the provider name
func (p *PayPalProvider) GetName() string {
	return model.PaymentMethodPayPal
}

// IsEnabled returns whether PayPal is enabled
func (p *PayPalProvider) IsEnabled() bool {
	return config.PayPalEnabled
}

// CreatePayment creates a PayPal order
func (p *PayPalProvider) CreatePayment(order *model.Order) (*PaymentResult, error) {
	if !p.IsEnabled() {
		return &PaymentResult{
			Success: false,
			Message: "PayPal payment is not enabled",
		}, nil
	}

	if p.client == nil {
		if err := p.initClient(); err != nil {
			return &PaymentResult{
				Success: false,
				Message: "PayPal client not initialized",
			}, err
		}
	}

	// Create PayPal order
	ctx := context.Background()

	// Prepare purchase units
	purchaseUnits := []paypal.PurchaseUnitRequest{
		{
			ReferenceID: order.TradeNo,
			Description: fmt.Sprintf("One API Quota - $%.2f", order.Amount),
			Amount: &paypal.PurchaseUnitAmount{
				Currency: "USD",
				Value:    fmt.Sprintf("%.2f", order.Amount),
			},
		},
	}

	// Create order with payment source
	paymentSource := &paypal.PaymentSource{}
	appContext := &paypal.ApplicationContext{
		ReturnURL: fmt.Sprintf("%s/topup?success=true&trade_no=%s", config.ServerAddress, order.TradeNo),
		CancelURL: fmt.Sprintf("%s/topup?cancelled=true&trade_no=%s", config.ServerAddress, order.TradeNo),
	}

	createOrderResult, err := p.client.CreateOrder(ctx, paypal.OrderIntentCapture, purchaseUnits, paymentSource, appContext)
	if err != nil {
		logger.Errorf(ctx, "Failed to create PayPal order: %v", err)
		return &PaymentResult{
			Success: false,
			Message: fmt.Sprintf("Failed to create PayPal order: %v", err),
		}, err
	}

	// Find the approval URL
	var approvalURL string
	for _, link := range createOrderResult.Links {
		if link.Rel == "approve" {
			approvalURL = link.Href
			break
		}
	}

	return &PaymentResult{
		Success:    true,
		Message:    "PayPal order created",
		PaymentUrl: approvalURL,
		TradeNo:    order.TradeNo,
		OutTradeNo: createOrderResult.ID,
	}, nil
}

// HandleCallback handles PayPal webhook events
func (p *PayPalProvider) HandleCallback(data []byte) (*CallbackResult, error) {
	if !p.IsEnabled() {
		return &CallbackResult{
			Success: false,
			Message: "PayPal payment is not enabled",
		}, nil
	}

	// Parse the webhook event - using map for flexibility
	var event map[string]interface{}
	if err := json.Unmarshal(data, &event); err != nil {
		return &CallbackResult{
			Success: false,
			Message: "Failed to parse PayPal webhook data",
		}, err
	}

	// Get event type
	eventType, _ := event["event_type"].(string)

	// Handle different event types
	switch eventType {
	case "CHECKOUT.ORDER.APPROVED", "PAYMENT.CAPTURE.COMPLETED":
		// Extract order information from the resource
		resource, ok := event["resource"].(map[string]interface{})
		if !ok {
			return &CallbackResult{
				Success: false,
				Message: "Invalid resource format",
			}, nil
		}

		var tradeNo, outTradeNo string

		// Try to get trade_no from reference_id or custom_id
		if refID, ok := resource["reference_id"].(string); ok {
			tradeNo = refID
		}
		if customID, ok := resource["custom_id"].(string); ok {
			tradeNo = customID
		}
		if id, ok := resource["id"].(string); ok {
			outTradeNo = id
		}

		return &CallbackResult{
			Success:    true,
			TradeNo:    tradeNo,
			OutTradeNo: outTradeNo,
			Message:    "Payment completed",
		}, nil

	default:
		logger.Infof(context.Background(), "Unhandled PayPal event type: %s", eventType)
		return &CallbackResult{
			Success: false,
			Message: fmt.Sprintf("Unhandled event type: %s", eventType),
		}, nil
	}
}

// CaptureOrder captures a PayPal order after approval
func (p *PayPalProvider) CaptureOrder(orderID string) (*paypal.CaptureOrderResponse, error) {
	if p.client == nil {
		if err := p.initClient(); err != nil {
			return nil, err
		}
	}

	ctx := context.Background()
	return p.client.CaptureOrder(ctx, orderID, paypal.CaptureOrderRequest{})
}

// GetOrder retrieves a PayPal order by ID
func (p *PayPalProvider) GetOrder(orderID string) (*paypal.Order, error) {
	if p.client == nil {
		if err := p.initClient(); err != nil {
			return nil, err
		}
	}

	ctx := context.Background()
	return p.client.GetOrder(ctx, orderID)
}
