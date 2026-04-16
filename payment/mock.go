package payment

import (
	"fmt"

	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/model"
)

// MockProvider implements PaymentProvider for testing
type MockProvider struct {
	name string
}

// NewMockStripeProvider creates a mock Stripe provider for testing
func NewMockStripeProvider() *MockProvider {
	return &MockProvider{name: model.PaymentMethodStripe}
}

// NewMockPayPalProvider creates a mock PayPal provider for testing
func NewMockPayPalProvider() *MockProvider {
	return &MockProvider{name: model.PaymentMethodPayPal}
}

// NewMockWorldFirstProvider creates a mock WorldFirst provider for testing
func NewMockWorldFirstProvider() *MockProvider {
	return &MockProvider{name: model.PaymentMethodWorldFirst}
}

// GetName returns the provider name
func (p *MockProvider) GetName() string {
	return p.name
}

// IsEnabled returns whether the mock provider is enabled
func (p *MockProvider) IsEnabled() bool {
	return config.PaymentTestMode
}

// CreatePayment creates a mock payment
func (p *MockProvider) CreatePayment(order *model.Order) (*PaymentResult, error) {
	// Return a mock payment URL that simulates the payment flow
	mockURL := fmt.Sprintf("%s/topup/mock-payment?trade_no=%s&amount=%.2f&method=%s",
		config.ServerAddress, order.TradeNo, order.Amount, p.name)

	return &PaymentResult{
		Success:    true,
		Message:    "Mock payment created",
		PaymentUrl: mockURL,
		TradeNo:    order.TradeNo,
		OutTradeNo: "MOCK_" + order.TradeNo,
	}, nil
}

// HandleCallback handles mock payment callback
func (p *MockProvider) HandleCallback(data []byte) (*CallbackResult, error) {
	return &CallbackResult{
		Success: true,
		Message: "Mock payment completed",
	}, nil
}
