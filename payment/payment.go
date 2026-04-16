package payment

import (
	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/helper"
	"github.com/songquanpeng/one-api/common/random"
	"github.com/songquanpeng/one-api/model"
)

// PaymentResult represents the result of a payment creation
type PaymentResult struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	PaymentUrl  string `json:"payment_url,omitempty"`  // URL to redirect user for payment
	TradeNo     string `json:"trade_no,omitempty"`     // Internal trade number
	OutTradeNo  string `json:"out_trade_no,omitempty"` // External payment ID (e.g., Stripe PaymentIntent ID)
}

// PaymentProvider defines the interface for payment providers
type PaymentProvider interface {
	// CreatePayment creates a payment and returns payment URL or session info
	CreatePayment(order *model.Order) (*PaymentResult, error)

	// HandleCallback handles the payment callback/webhook
	HandleCallback(data []byte) (*CallbackResult, error)

	// GetName returns the provider name
	GetName() string

	// IsEnabled returns whether the provider is enabled
	IsEnabled() bool
}

// CallbackResult represents the result of a payment callback
type CallbackResult struct {
	Success    bool   `json:"success"`
	TradeNo    string `json:"trade_no"`
	OutTradeNo string `json:"out_trade_no"`
	Message    string `json:"message"`
}

// PaymentManager manages payment providers
type PaymentManager struct {
	providers map[string]PaymentProvider
}

// Global payment manager instance
var Manager *PaymentManager

// Init initializes the payment manager with all providers
func Init() {
	Manager = &PaymentManager{
		providers: make(map[string]PaymentProvider),
	}

	// Register providers based on configuration
	if config.PaymentTestMode {
		// Use mock providers in test mode
		if config.StripeEnabled {
			Manager.RegisterProvider(NewMockStripeProvider())
		}
		if config.PayPalEnabled {
			Manager.RegisterProvider(NewMockPayPalProvider())
		}
		if config.WorldFirstEnabled {
			Manager.RegisterProvider(NewMockWorldFirstProvider())
		}
	} else {
		// Use real providers
		Manager.RegisterProvider(NewStripeProvider())
		Manager.RegisterProvider(NewPayPalProvider())
		Manager.RegisterProvider(NewWorldFirstProvider())
	}
}

// RegisterProvider registers a payment provider
func (pm *PaymentManager) RegisterProvider(provider PaymentProvider) {
	pm.providers[provider.GetName()] = provider
}

// GetProvider returns a payment provider by name
func (pm *PaymentManager) GetProvider(name string) PaymentProvider {
	return pm.providers[name]
}

// GetEnabledProviders returns all enabled providers
func (pm *PaymentManager) GetEnabledProviders() []PaymentProvider {
	var enabled []PaymentProvider
	for _, provider := range pm.providers {
		if provider.IsEnabled() {
			enabled = append(enabled, provider)
		}
	}
	return enabled
}

// GenerateTradeNo generates a unique trade number
func GenerateTradeNo() string {
	return "PAY" + helper.GetTimeString() + random.GetRandomNumberString(8)
}
