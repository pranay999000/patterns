package payment

import (
	"context"
	"time"
)

type PaymentRequest struct {
	Amount			int64
	Currency		string
	Description		string
	CustomerID		string
	CardToken		string
	MetaData		map[string]any
}

type PaymentStatus string

const (
	StatusPending		PaymentStatus = "pending"
	StatusSuccessed		PaymentStatus = "successed"
	StatusFailed		PaymentStatus = "failed"
)

type PaymentResponse struct {
	TransactionID	string
	Status			PaymentStatus
	Amount			int64
	Currency		string
	ProcessedAt		time.Time
	GatewayRef		string
}

type RefundStatus string

const (
	RefundPending		RefundStatus = "pending"
	RefundSuccessed		RefundStatus = "successed"
	RefundFailed		RefundStatus = "failed"
)

type RefundResponse struct {
	RefundID		string
	Status			RefundStatus
	Amount			int64
	ProcessedAt		time.Time
}

type Transaction struct {
	ID				string
	Amount			int64
	Currency		string
	Status			PaymentStatus
	CreatedAt		time.Time
	Description		string
}

type PaymentGateway interface {
	ProcessPayment(ctx context.Context, req PaymentRequest) (*PaymentResponse, error)
	RefundPayment(ctx context.Context, transactionID string, amount int64) (*RefundResponse, error)
	GetTransaction(ctx context.Context, transactionID string) (*Transaction, error)
}