package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pranay999000/adapter/payment-service/internal/payment"
	"github.com/pranay999000/adapter/payment-service/internal/payment/adapters"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/paypal"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/square"
	"github.com/pranay999000/adapter/payment-service/internal/thirdparty/stripe"
	"github.com/pranay999000/adapter/payment-service/pkg/config"
)

func main() {
	cfg := config.Load()

	stripeClient := stripe.NewClient(cfg.Stripe.SecretKey)
	paypalClient := paypal.NewClient(cfg.PayPal.ClientID, cfg.PayPal.ClientSecret, cfg.PayPal.Environment)
	squareClient := square.NewClient(cfg.Square.AccessToken, cfg.Square.LocationID)

	stripeAdapter := adapters.NewStripeAdapter(stripeClient)
	paypalAdapter := adapters.NewPayPalAdapter(paypalClient)
	squareAdapter := adapters.NewSquareAdapter(squareClient)

	service := payment.NewService()
	service.RegisterGateway("stripe", stripeAdapter)
	service.RegisterGateway("paypal", paypalAdapter)
	service.RegisterGateway("square", squareAdapter)

	ctx := context.Background()

	paymentReq := payment.PaymentRequest{
		Amount: 		5000,
		Currency:    	"USD",
		Description: 	"Premium subscription",
		CustomerID:  	"cust_123",
		CardToken:   	"tok_visa",
	}

	gateways := []string{"stripe", "paypal", "square"}

	for _, gateway := range gateways {
		fmt.Printf("\n=== Processing payment through %s ===\n", gateway)

		resp, err := service.ProcessPayment(ctx, gateway, paymentReq)
		if err != nil {
			log.Printf("Error with %s: %v\n", gateway, err)
			continue
		}

		fmt.Printf("✓ Payment successful!\n")
		fmt.Printf("  Transaction ID: %s\n", resp.TransactionID)
		fmt.Printf("  Status: %s\n", resp.Status)
		fmt.Printf("  Amount: $%.2f %s\n", float64(resp.Amount)/100, resp.Currency)
		fmt.Printf("  Processed at: %s\n", resp.ProcessedAt)

		fmt.Printf("\n  Issuing refund...\n")

		refund, err := service.Refund(ctx, gateway, resp.TransactionID, 1000)
		if err != nil {
			log.Printf("  Refund error: %v\n", err)
			continue
		}

		fmt.Printf("  ✓ Refund successful! ID: %s, Amount: $%.2f\n", 
			refund.RefundID, float64(refund.Amount)/100)
	}

	fmt.Println("\n✓ All payment gateways working through unified interface!")
	
}