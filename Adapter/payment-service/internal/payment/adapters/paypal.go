package adapters

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/pranay999000/adapter/payment-service/internal/payment"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/paypal"
)

type PayPalAdapter struct {
	client		*paypal.Client
}

func NewPayPalAdapter(client *paypal.Client) *PayPalAdapter {
	return &PayPalAdapter{ client: client }
}

func (a *PayPalAdapter) ProcessPayment(ctx context.Context, req payment.PaymentRequest) (*payment.PaymentResponse, error) {
	
	amountDollars := float64(req.Amount) / 100.0

	paypalPayment := paypal.Payment{
		Intent: "sale",
		Payer: paypal.Payer{
			PaymentMethod: "paypal",
		},
		Transactions: []paypal.PaymentTransaction{
			{
				Amount: paypal.Amount{
					Total: 		fmt.Sprintf("%.2f", amountDollars),
					Currency: 	req.Currency,
				},
				Description: req.Description,
			},
		},
	}

	resp, err := a.client.CreatePayment(ctx, paypalPayment)
	if err != nil {
		return nil, fmt.Errorf("paypal payment failed: %w", err)
	}

	exec := paypal.PaymentExecution{
		PayerID: req.CustomerID,
		Transactions: paypalPayment.Transactions,
	}

	finalResp, err := a.client.ExecutePayment(ctx, resp.ID, exec)
	if err != nil {
		return nil, fmt.Errorf("paypal execution failed: %w", err)
	}

	status := payment.StatusFailed
	if finalResp.State == "approved" {
		status = payment.StatusSuccessed
	}

	createdAt, _ := time.Parse(time.RFC3339, finalResp.CreateTime)

	return &payment.PaymentResponse{
		TransactionID: 		finalResp.ID,
		Status: 			status,
		Amount: 			req.Amount,
		Currency: 			req.Currency,
		ProcessedAt: 		createdAt,
		GatewayRef: 		finalResp.ID,
	}, nil

}

func (a *PayPalAdapter) RefundPayment(ctx context.Context, transactionId string, amount int64) (*payment.RefundResponse, error) {

	amountInDollars := float64(amount) / 100.0

	refundReq := paypal.RefundRequest{
		Amount: paypal.Amount{
			Total: fmt.Sprintf("%.2f", amountInDollars),
			Currency: "USD",
		},
	}

	refund, err := a.client.RefundSale(ctx, transactionId, refundReq)
	if err != nil {
		return nil, fmt.Errorf("paypal refund failed: %w", err)
	}

	status := payment.RefundFailed
	if refund.State == "completed" {
		status = payment.RefundSuccessed
	}

	createdAt, _ := time.Parse(time.RFC3339, refund.CreateTime)

	return &payment.RefundResponse{
		RefundID: 		refund.ID,
		Status: 		status,
		Amount: 		amount,
		ProcessedAt: 	createdAt,
	}, nil

}

func (a *PayPalAdapter) GetTransaction(ctx context.Context, transactionId string) (*payment.Transaction, error) {
	
	resp, err := a.client.GetPayment(ctx, transactionId)
	if err != nil {
		return nil, fmt.Errorf("paypal get payment failed: %w", err)
	}

	status := payment.StatusFailed
	if resp.State == "approved" {
		status = payment.StatusSuccessed
	}

	var amount int64

	if len(resp.Transactions) > 0 {
		amountFloat, _ := strconv.ParseFloat(resp.Transactions[0].Amount.Total, 64)
		amount = int64(amountFloat * 100)
	}

	createdAt, _ := time.Parse(time.RFC3339, resp.CreateTime)

	return &payment.Transaction{
		ID: 		resp.ID,
		Amount: 	amount,
		Currency: 	"USD",
		Status: 	status,
		CreatedAt: 	createdAt,
	}, nil

}

