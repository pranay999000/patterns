package square

import (
	"context"
	"fmt"
	"time"
)

type Client struct {
	AccessToken string
	LocationID  string
}

func NewClient(token, locationID string) *Client {
	return &Client{
		AccessToken: token,
		LocationID:  locationID,
	}
}

type CreatePaymentRequest struct {
	SourceID     string
	AmountMoney  Money
	LocationID   string
	ReferenceID  string
	Note         string
}

type Money struct {
	Amount   int64
	Currency string
}

type Payment struct {
	ID          string
	Status      string
	AmountMoney Money
	CreatedAt   string
	Note        string
}

type CreateRefundRequest struct {
	PaymentID   string
	AmountMoney Money
	Reason      string
}

type Refund struct {
	ID          string
	Status      string
	AmountMoney Money
	CreatedAt   string
}

func (c *Client) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*Payment, error) {
	fmt.Printf("[SQUARE] Creating payment: %+v\n", req)
	
	return &Payment{
		ID:          fmt.Sprintf("sqpay_%d", time.Now().Unix()),
		Status:      "COMPLETED",
		AmountMoney: req.AmountMoney,
		CreatedAt:   time.Now().Format(time.RFC3339),
		Note:        req.Note,
	}, nil
}

func (c *Client) CreateRefund(ctx context.Context, req CreateRefundRequest) (*Refund, error) {
	fmt.Printf("[SQUARE] Creating refund: %+v\n", req)
	
	return &Refund{
		ID:          fmt.Sprintf("sqref_%d", time.Now().Unix()),
		Status:      "COMPLETED",
		AmountMoney: req.AmountMoney,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}, nil
}

func (c *Client) GetPayment(ctx context.Context, paymentID string) (*Payment, error) {
	fmt.Printf("[SQUARE] Getting payment: %s\n", paymentID)
	
	return &Payment{
		ID:     paymentID,
		Status: "COMPLETED",
		AmountMoney: Money{
			Amount:   5000,
			Currency: "USD",
		},
		CreatedAt: time.Now().Format(time.RFC3339),
	}, nil
}