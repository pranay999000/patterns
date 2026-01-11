package adapters

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/adapter/payment-service/internal/payment"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/square"
)

type SquareAdapter struct {
	client		*square.Client
}

func NewSquareAdapter(client *square.Client) *SquareAdapter {
	return &SquareAdapter{ client: client }
}

func (a *SquareAdapter) ProcessPayment(ctx context.Context, req payment.PaymentRequest) (*payment.PaymentResponse, error) {

	squareReq := square.CreatePaymentRequest{
		SourceID: req.CardToken,
		AmountMoney: square.Money{
			Amount: req.Amount,
			Currency: req.Currency,
		},
		LocationID: a.client.LocationID,
		ReferenceID: req.CustomerID,
		Note: req.Description,
	}

	squarePayment, err := a.client.CreatePayment(ctx, squareReq)
	if err != nil {
		return nil, fmt.Errorf("square payment failed: %w", err)
	}

	status := payment.StatusFailed
	switch squarePayment.Status {
	case "COMPLETED":
		status = payment.StatusSuccessed
	case "PENDING":
		status = payment.StatusPending
	}

	createdAt, _ := time.Parse(time.RFC3339, squarePayment.CreatedAt)

	return &payment.PaymentResponse{
		TransactionID: 		squarePayment.ID,
		Status: 			status,
		Amount: 			squarePayment.AmountMoney.Amount,
		Currency: 			squarePayment.AmountMoney.Currency,
		ProcessedAt: 		createdAt,
		GatewayRef: 		squarePayment.ID,
	}, nil

} 

func (a *SquareAdapter) RefundPayment(ctx context.Context, transactionId string, amount int64) (*payment.RefundResponse, error) {

	refundReq := square.CreateRefundRequest{
		PaymentID: transactionId,
		AmountMoney: square.Money{
			Amount: amount,
			Currency: "USD",
		},
		Reason: "Customer refund",
	}

	refund, err := a.client.CreateRefund(ctx, refundReq)
	if err != nil {
		return nil, fmt.Errorf("square refund failed: %w", err)
	}

	status := payment.RefundFailed
	if refund.Status == "COMPLETED" {
		status = payment.RefundSuccessed
	}

	createdAt, _ := time.Parse(time.RFC3339, refund.CreatedAt)

	return &payment.RefundResponse{
		RefundID: 		refund.ID,
		Status: 		status,
		Amount: 		refund.AmountMoney.Amount,
		ProcessedAt: 	createdAt,
	}, nil

}

func (a *SquareAdapter) GetTransaction(ctx context.Context, transactionId string) (*payment.Transaction, error) {
	
	squarePayment, err := a.client.GetPayment(ctx, transactionId)
	if err != nil {
		return nil, fmt.Errorf("square get payment failed: %w", err)
	}

	status := payment.StatusFailed
	if squarePayment.Status == "COMPLETED" {
		status = payment.StatusSuccessed
	}

	createdAt, _ := time.Parse(time.RFC3339, squarePayment.CreatedAt)

	return &payment.Transaction{
		ID: 			squarePayment.ID,
		Amount: 		squarePayment.AmountMoney.Amount,
		Currency: 		squarePayment.AmountMoney.Currency,
		Status: 		status,
		CreatedAt: 		createdAt,
	}, nil

}