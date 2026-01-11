package adapters

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/adapter/payment-service/internal/payment"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/stripe"
)

type StripeAdapter struct {
	client		*stripe.Client
}

func NewStripeAdapter(client *stripe.Client) *StripeAdapter {
	return &StripeAdapter{
		client: client,
	}
}

func (a *StripeAdapter) ProcessPayment(ctx context.Context, req payment.PaymentRequest) (*payment.PaymentResponse, error) {

	chargeParams := stripe.ChargeParams{
		AmountInCents: 		req.Amount,
		CurrencyCode: 		req.Currency,
		Source: 			req.CardToken,
		CustomerRef: 		req.CustomerID,
		Memo: 				req.Description,
	}

	charge, err := a.client.CreateCharge(ctx, chargeParams)
	if err != nil {
		return nil, fmt.Errorf("stripe charge failed: %w", err)
	}

	status := payment.StatusFailed
	switch charge.Status {
	case "success":
		status = payment.StatusSuccessed
	case "pending":
		status = payment.StatusPending
	}

	return &payment.PaymentResponse{
		TransactionID: 	charge.ID,
		Status: 		status,
		Amount: 		charge.Amount,
		Currency:		charge.Currency,
		ProcessedAt: 	time.Unix(charge.Created, 0),
		GatewayRef:	 	charge.ID,
	}, nil

}

func (a *StripeAdapter) RefundPayment(ctx context.Context, transactionId string, amount int64) (*payment.RefundResponse, error) {
	
	refundParams := stripe.RefundParams{
		ChargeID:	transactionId,
		Amount: 	amount,
	}

	refund, err := a.client.CreateRefund(ctx, refundParams)
	if err != nil {
		return nil, fmt.Errorf("stripe refund failed: %w", err)
	}

	status := payment.RefundFailed
	if refund.Status == "successed" {
		status = payment.RefundSuccessed
	}

	return &payment.RefundResponse{
		RefundID: 		refund.ID,
		Status: 		status,
		Amount: 		refund.Amount,
		ProcessedAt: 	time.Unix(refund.Created, 0),
	}, nil

}

func (a *StripeAdapter) GetTransaction(ctx context.Context, transactionId string) (*payment.Transaction, error) {
	
	charge, err := a.client.RetriveCharge(ctx, transactionId)
	if err != nil {
		return nil, fmt.Errorf("stripe retrieve failed: %w", err)
	}

	status := payment.StatusFailed
	if charge.Status == "success" {
		status = payment.StatusSuccessed
	}

	return &payment.Transaction{
		ID:				charge.ID,
		Amount: 		charge.Amount,
		Currency: 		charge.Currency,
		Status: 		status,
		CreatedAt: 		time.Unix(charge.Created, 0),
		Description: 	charge.Description,
	}, nil

}