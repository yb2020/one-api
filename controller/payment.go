package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/common/helper"
	"github.com/songquanpeng/one-api/common/logger"
	"github.com/songquanpeng/one-api/model"
	"github.com/songquanpeng/one-api/payment"
)

// CreatePaymentRequest represents the request to create a payment
type CreatePaymentRequest struct {
	Amount        float64 `json:"amount" binding:"required,min=1"`         // Payment amount in USD
	PaymentMethod string  `json:"payment_method" binding:"required"`      // stripe/paypal/worldfirst
}

// CreatePayment creates a new payment order
func CreatePayment(c *gin.Context) {
	userId := c.GetInt(ctxkey.Id)
	if userId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户未登录",
		})
		return
	}

	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	// Validate payment method
	validMethods := map[string]bool{
		model.PaymentMethodStripe:     true,
		model.PaymentMethodPayPal:     true,
		model.PaymentMethodWorldFirst: true,
	}
	if !validMethods[req.PaymentMethod] {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的支付方式",
		})
		return
	}

	// Get payment provider
	provider := payment.Manager.GetProvider(req.PaymentMethod)
	if provider == nil || !provider.IsEnabled() {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "该支付方式未启用",
		})
		return
	}

	// Calculate quota based on amount (1 USD = 500000 quota by default)
	quota := int64(req.Amount * float64(config.QuotaPerUnit))

	// Create order
	order := &model.Order{
		UserId:        userId,
		TradeNo:       payment.GenerateTradeNo(),
		Amount:        req.Amount,
		Quota:         quota,
		PaymentMethod: req.PaymentMethod,
		Status:        model.OrderStatusPending,
		CreatedTime:   helper.GetTimestamp(),
	}

	if err := order.Insert(); err != nil {
		logger.Errorf(context.Background(), "Failed to create order: %v", err)
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "创建订单失败",
		})
		return
	}

	// Create payment with provider
	result, err := provider.CreatePayment(order)
	if err != nil || !result.Success {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": result.Message,
		})
		return
	}

	// Update order with external trade number if available
	if result.OutTradeNo != "" {
		order.OutTradeNo = result.OutTradeNo
		_ = order.Update()
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "订单创建成功",
		"data": gin.H{
			"trade_no":     order.TradeNo,
			"payment_url":  result.PaymentUrl,
			"amount":       order.Amount,
			"quota":        order.Quota,
			"out_trade_no": order.OutTradeNo,
		},
	})
}

// GetUserOrders returns orders for the current user
func GetUserOrders(c *gin.Context) {
	userId := c.GetInt(ctxkey.Id)
	if userId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户未登录",
		})
		return
	}

	startIdx, _ := strconv.Atoi(c.DefaultQuery("p", "0"))
	num, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if num > 100 {
		num = 100
	}

	orders, err := model.GetUserOrders(userId, startIdx, num)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "获取订单失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    orders,
	})
}

// GetOrderStatus returns the status of a specific order
func GetOrderStatus(c *gin.Context) {
	userId := c.GetInt(ctxkey.Id)
	if userId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户未登录",
		})
		return
	}

	tradeNo := c.Param("trade_no")
	order, err := model.GetOrderByTradeNo(tradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单不存在",
		})
		return
	}

	// Ensure the order belongs to the user (or user is admin)
	if order.UserId != userId {
		userRole := c.GetInt(ctxkey.Role)
		if userRole < model.RoleAdminUser {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无权查看此订单",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    order,
	})
}

// HandleStripeCallback handles Stripe webhook callback
func HandleStripeCallback(c *gin.Context) {
	provider := payment.Manager.GetProvider(model.PaymentMethodStripe)
	if provider == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stripe not configured"})
		return
	}

	stripeProvider, ok := provider.(*payment.StripeProvider)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider type"})
		return
	}

	result, err := stripeProvider.HandleWebhook(c.Request)
	if err != nil || !result.Success {
		logger.Errorf(context.Background(), "Stripe webhook failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook processing failed"})
		return
	}

	// Complete the order if payment was successful
	if result.TradeNo != "" {
		ctx := context.Background()
		if err := model.CompleteOrder(ctx, result.TradeNo, result.OutTradeNo); err != nil {
			logger.Errorf(ctx, "Failed to complete order %s: %v", result.TradeNo, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

// HandlePayPalCallback handles PayPal webhook callback
func HandlePayPalCallback(c *gin.Context) {
	provider := payment.Manager.GetProvider(model.PaymentMethodPayPal)
	if provider == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PayPal not configured"})
		return
	}

	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	result, err := provider.HandleCallback(body)
	if err != nil || !result.Success {
		logger.Errorf(context.Background(), "PayPal webhook failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook processing failed"})
		return
	}

	// Complete the order if payment was successful
	if result.TradeNo != "" {
		ctx := context.Background()
		if err := model.CompleteOrder(ctx, result.TradeNo, result.OutTradeNo); err != nil {
			logger.Errorf(ctx, "Failed to complete order %s: %v", result.TradeNo, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

// HandleWorldFirstCallback handles World First callback (manual confirmation)
func HandleWorldFirstCallback(c *gin.Context) {
	// World First uses manual confirmation or custom integration
	// This endpoint can be called manually by admin or via custom integration

	var req struct {
		TradeNo    string `json:"trade_no" binding:"required"`
		OutTradeNo string `json:"out_trade_no"`
		Signature  string `json:"signature"` // Optional signature for verification
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误",
		})
		return
	}

	// TODO: Add signature verification for security

	ctx := context.Background()
	if err := model.CompleteOrder(ctx, req.TradeNo, req.OutTradeNo); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单完成失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "订单已完成",
	})
}

// GetAllOrders returns all orders (admin only)
func GetAllOrders(c *gin.Context) {
	startIdx, _ := strconv.Atoi(c.DefaultQuery("p", "0"))
	num, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if num > 100 {
		num = 100
	}

	orders, err := model.GetAllOrders(startIdx, num)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "获取订单失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    orders,
	})
}

// SearchOrders searches orders by keyword (admin only)
func SearchOrders(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "请提供搜索关键词",
		})
		return
	}

	orders, err := model.SearchOrders(keyword)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "搜索失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    orders,
	})
}

// GetPaymentMethods returns available payment methods
func GetPaymentMethods(c *gin.Context) {
	methods := []gin.H{}

	if config.StripeEnabled {
		methods = append(methods, gin.H{
			"name":         model.PaymentMethodStripe,
			"display_name": "Stripe",
			"icon":         "credit_card",
			"enabled":      true,
		})
	}

	if config.PayPalEnabled {
		methods = append(methods, gin.H{
			"name":         model.PaymentMethodPayPal,
			"display_name": "PayPal",
			"icon":         "paypal",
			"enabled":      true,
		})
	}

	if config.WorldFirstEnabled {
		methods = append(methods, gin.H{
			"name":         model.PaymentMethodWorldFirst,
			"display_name": "World First",
			"icon":         "bank",
			"enabled":      true,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    methods,
	})
}

// GetStripePublishableKey returns the Stripe publishable key for frontend
func GetStripePublishableKey(c *gin.Context) {
	if !config.StripeEnabled {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "Stripe not enabled",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"publishable_key": config.StripePublishableKey,
		},
	})
}

// CancelOrder cancels a pending order
func CancelOrder(c *gin.Context) {
	userId := c.GetInt(ctxkey.Id)
	if userId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户未登录",
		})
		return
	}

	tradeNo := c.Param("trade_no")
	order, err := model.GetOrderByTradeNo(tradeNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单不存在",
		})
		return
	}

	// Ensure the order belongs to the user
	if order.UserId != userId {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无权操作此订单",
		})
		return
	}

	if err := order.CancelOrder(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "取消订单失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "订单已取消",
	})
}

// init registers the payment module
func init() {
	// Initialize payment manager
	payment.Init()
}

// MockPaymentPage handles the mock payment page for testing
func MockPaymentPage(c *gin.Context) {
	tradeNo := c.Query("trade_no")
	amount := c.Query("amount")
	method := c.Query("method")

	c.HTML(http.StatusOK, "mock_payment.html", gin.H{
		"trade_no": tradeNo,
		"amount":   amount,
		"method":   method,
	})
}

// CompleteMockPayment completes a mock payment for testing
func CompleteMockPayment(c *gin.Context) {
	var req struct {
		TradeNo string `json:"trade_no" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误",
		})
		return
	}

	ctx := context.Background()
	if err := model.CompleteOrder(ctx, req.TradeNo, "MOCK_"+req.TradeNo); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "订单完成失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "支付成功",
	})
}
