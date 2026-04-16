package model

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/songquanpeng/one-api/common"
	"github.com/songquanpeng/one-api/common/helper"
)

// Order status constants
const (
	OrderStatusPending   = 1 // 待支付
	OrderStatusPaid      = 2 // 已支付
	OrderStatusCancelled = 3 // 已取消
	OrderStatusRefunded  = 4 // 已退款
)

// Payment method constants
const (
	PaymentMethodStripe     = "stripe"
	PaymentMethodPayPal     = "paypal"
	PaymentMethodWorldFirst = "worldfirst"
)

// Order represents a payment order
type Order struct {
	Id            int     `json:"id"`
	UserId        int     `json:"user_id" gorm:"index"`
	TradeNo       string  `json:"trade_no" gorm:"uniqueIndex"`        // 内部订单号
	OutTradeNo    string  `json:"out_trade_no"`                       // 外部订单号 (Stripe/PayPal等)
	Amount        float64 `json:"amount"`                             // 支付金额（美元）
	Quota         int64   `json:"quota"`                              // 充值额度
	PaymentMethod string  `json:"payment_method" gorm:"index"`        // stripe/paypal/worldfirst
	Status        int     `json:"status" gorm:"default:1;index"`      // 1待支付 2已支付 3已取消 4已退款
	CreatedTime   int64   `json:"created_time" gorm:"bigint;index"`
	PaidTime      int64   `json:"paid_time" gorm:"bigint"`
	CancelledTime int64   `json:"cancelled_time" gorm:"bigint"`
}

// GetUserOrders retrieves orders for a specific user
func GetUserOrders(userId int, startIdx int, num int) ([]*Order, error) {
	var orders []*Order
	err := DB.Where("user_id = ?", userId).Order("id desc").Limit(num).Offset(startIdx).Find(&orders).Error
	return orders, err
}

// GetOrderByTradeNo retrieves an order by internal trade number
func GetOrderByTradeNo(tradeNo string) (*Order, error) {
	if tradeNo == "" {
		return nil, errors.New("trade_no is empty")
	}
	order := &Order{}
	err := DB.Where("trade_no = ?", tradeNo).First(order).Error
	if err != nil {
		return nil, err
	}
	return order, nil
}

// GetOrderByOutTradeNo retrieves an order by external trade number
func GetOrderByOutTradeNo(outTradeNo string) (*Order, error) {
	if outTradeNo == "" {
		return nil, errors.New("out_trade_no is empty")
	}
	order := &Order{}
	err := DB.Where("out_trade_no = ?", outTradeNo).First(order).Error
	if err != nil {
		return nil, err
	}
	return order, nil
}

// GetOrderById retrieves an order by ID
func GetOrderById(id int) (*Order, error) {
	if id == 0 {
		return nil, errors.New("id is empty")
	}
	order := &Order{}
	err := DB.First(order, "id = ?", id).Error
	return order, err
}

// Insert creates a new order
func (order *Order) Insert() error {
	return DB.Create(order).Error
}

// Update updates an order
func (order *Order) Update() error {
	return DB.Model(order).Select("out_trade_no", "status", "paid_time", "cancelled_time").Updates(order).Error
}

// CompleteOrder marks an order as paid and adds quota to user
func CompleteOrder(ctx context.Context, tradeNo string, outTradeNo string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		order := &Order{}
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("trade_no = ?", tradeNo).First(order).Error; err != nil {
			return errors.New("order not found")
		}

		if order.Status == OrderStatusPaid {
			// Already paid, idempotent return
			return nil
		}

		if order.Status != OrderStatusPending {
			return errors.New("order status is not pending")
		}

		// Update order status
		order.OutTradeNo = outTradeNo
		order.Status = OrderStatusPaid
		order.PaidTime = helper.GetTimestamp()
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		// Add quota to user
		if err := tx.Model(&User{}).Where("id = ?", order.UserId).Update("quota", gorm.Expr("quota + ?", order.Quota)).Error; err != nil {
			return err
		}

		// Record log
		RecordLog(ctx, order.UserId, LogTypeTopup, fmt.Sprintf("通过 %s 充值 $%.2f (%s)", order.PaymentMethod, order.Amount, common.LogQuota(order.Quota)))

		return nil
	})
}

// CancelOrder cancels an order
func (order *Order) CancelOrder() error {
	if order.Status != OrderStatusPending {
		return errors.New("only pending orders can be cancelled")
	}
	order.Status = OrderStatusCancelled
	order.CancelledTime = helper.GetTimestamp()
	return DB.Save(order).Error
}

// GetAllOrders retrieves all orders (admin only)
func GetAllOrders(startIdx int, num int) ([]*Order, error) {
	var orders []*Order
	err := DB.Order("id desc").Limit(num).Offset(startIdx).Find(&orders).Error
	return orders, err
}

// SearchOrders searches orders by keyword
func SearchOrders(keyword string) ([]*Order, error) {
	var orders []*Order
	err := DB.Where("trade_no = ? OR out_trade_no = ? OR user_id = ?", keyword, keyword, keyword).
		Order("id desc").Find(&orders).Error
	return orders, err
}

// GetOrderStats returns order statistics
func GetOrderStats() (map[string]interface{}, error) {
	var totalOrders int64
	var totalAmount float64
	var pendingOrders int64

	if err := DB.Model(&Order{}).Count(&totalOrders).Error; err != nil {
		return nil, err
	}
	if err := DB.Model(&Order{}).Where("status = ?", OrderStatusPaid).Select("COALESCE(SUM(amount), 0)").Scan(&totalAmount).Error; err != nil {
		return nil, err
	}
	if err := DB.Model(&Order{}).Where("status = ?", OrderStatusPending).Count(&pendingOrders).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_orders":  totalOrders,
		"total_amount":  totalAmount,
		"pending_orders": pendingOrders,
	}, nil
}
