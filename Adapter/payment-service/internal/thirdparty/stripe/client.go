package stripe

import (
	"context"
	"fmt"
	"time"
)

type Client struct {
	SecretKey		string
}

func NewClient(secretKey string) *Client {
	return &Client{
		SecretKey: secretKey,
	}
}

type ChargeParams struct {
	AmountInCents		int64
	CurrencyCode		string
	Source				string
	CustomerRef			string
	Memo				string
}

type Charge struct {
	ID					string
	Status				string
	Amount				int64
	Currency			string
	Created				int64
	Description			string
}

type RefundParams struct {
	ChargeID			string
	Amount				int64
}

type Refund struct {
	ID 					string
	Status				string
	Amount				int64
	Created				int64
}

func (c *Client) CreateCharge(ctx context.Context, params ChargeParams) (*Charge, error) {
	
	fmt.Printf("[STRIPE] Creating charge: %+v\n", params)

	return &Charge{
		ID:				fmt.Sprintf("ch_stripe_%d", time.Now().Unix()),
		Status: 		"success",
		Amount:			params.AmountInCents,
		Currency: 		params.CurrencyCode,
		Created: 		time.Now().Unix(),
		Description: 	params.Memo,
	}, nil

}

func (c *Client) CreateRefund(ctx context.Context, params RefundParams) (*Refund, error) {

	fmt.Printf("[STRIPE] Creating refund: %+v\n", params)
	
	return &Refund{
		ID:      fmt.Sprintf("re_stripe_%d", time.Now().Unix()),
		Status:  "succeeded",
		Amount:  params.Amount,
		Created: time.Now().Unix(),
	}, nil

}

func (c *Client) RetriveCharge(ctx context.Context, chargeID string) (*Charge, error) {

	fmt.Printf("[STRIPE] Retrieving charge: %s\n", chargeID)

	return &Charge{
		ID:				chargeID,
		Status: 		"success",
		Amount:			5000,
		Currency: 		"usd",
		Created: 		time.Now().Unix(),
		Description: 	"Test Charge",
	}, nil

}