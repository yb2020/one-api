package payment

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/model"
)

// WorldFirstProvider implements PaymentProvider for World First
// Note: World First is primarily a cross-border payment/collection service,
// not a standard payment gateway like Stripe/PayPal.
// This implementation uses a link-based approach where users are redirected
// to an external payment page.
type WorldFirstProvider struct {
	apiKey      string
	apiSecret   string
	paymentLink string // Base payment link from World First
}

// NewWorldFirstProvider creates a new World First provider
func NewWorldFirstProvider() *WorldFirstProvider {
	return &WorldFirstProvider{
		apiKey:      config.WorldFirstApiKey,
		apiSecret:   config.WorldFirstApiSecret,
		paymentLink: config.WorldFirstPaymentLink,
	}
}

// GetName returns the provider name
func (p *WorldFirstProvider) GetName() string {
	return model.PaymentMethodWorldFirst
}

// IsEnabled returns whether World First is enabled
func (p *WorldFirstProvider) IsEnabled() bool {
	return config.WorldFirstEnabled
}

// CreatePayment creates a payment URL for World First
// Since World First doesn't provide a standard checkout API,
// we generate a payment link with order information as parameters
func (p *WorldFirstProvider) CreatePayment(order *model.Order) (*PaymentResult, error) {
	if !p.IsEnabled() {
		return &PaymentResult{
			Success: false,
			Message: "World First payment is not enabled",
		}, nil
	}

	// Build payment URL with order parameters
	// The admin should configure the payment link to accept these parameters
	// or use a custom payment page that handles them
	baseURL, err := url.Parse(p.paymentLink)
	if err != nil {
		return &PaymentResult{
			Success: false,
			Message: "Invalid World First payment link configuration",
		}, err
	}

	// Add query parameters
	params := url.Values{}
	params.Add("trade_no", order.TradeNo)
	params.Add("amount", fmt.Sprintf("%.2f", order.Amount))
	params.Add("user_id", strconv.Itoa(order.UserId))
	params.Add("quota", strconv.FormatInt(order.Quota, 10))
	params.Add("description", fmt.Sprintf("One API Quota - $%.2f", order.Amount))

	baseURL.RawQuery = params.Encode()
	paymentURL := baseURL.String()

	return &PaymentResult{
		Success:    true,
		Message:    "Payment link generated",
		PaymentUrl: paymentURL,
		TradeNo:    order.TradeNo,
	}, nil
}

// HandleCallback handles World First callback
// Since World First uses manual confirmation or custom integration,
// the callback should be handled by the admin's custom payment page
// which can call the admin API to complete the order
func (p *WorldFirstProvider) HandleCallback(data []byte) (*CallbackResult, error) {
	if !p.IsEnabled() {
		return &CallbackResult{
			Success: false,
			Message: "World First payment is not enabled",
		}, nil
	}

	// World First callback handling depends on the specific integration
	// This is a placeholder that can be customized based on the actual
	// World First integration method used
	// The admin may need to manually confirm payments or implement
	// a custom callback handler

	return &CallbackResult{
		Success: false,
		Message: "World First callbacks should be handled manually or via custom integration",
	}, nil
}

// GeneratePaymentLink generates a payment link for manual sharing
func (p *WorldFirstProvider) GeneratePaymentLink(order *model.Order) string {
	result, _ := p.CreatePayment(order)
	if result != nil && result.Success {
		return result.PaymentUrl
	}
	return ""
}

// Notes for World First Integration:
//
// World First is primarily a foreign exchange and international payments company.
// Unlike Stripe or PayPal, it doesn't provide a standard checkout SDK.
//
// Integration options:
// 1. Use World First's payment link feature (if available in your account)
// 2. Create a custom payment page that displays World First account details
// 3. Use World First's API for custom integration (requires business account)
//
// For this implementation:
// - Set WORLDFIRST_PAYMENT_LINK to your payment page URL
// - The payment page should accept trade_no, amount, user_id parameters
// - After payment, manually confirm using the admin API:
//   POST /api/topup { "user_id": X, "quota": Y, "remark": "World First payment" }
//
// Alternatively, you can use the order completion API:
//   This would require setting up a custom callback endpoint that the admin
//   can call when payment is confirmed.
