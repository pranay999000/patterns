package payment

import (
	"context"
	"fmt"
)

type Service struct {
	gateways		map[string]PaymentGateway
}

func NewService() *Service {
	return &Service{
		gateways: make(map[string]PaymentGateway),
	}
}

func (s *Service) RegisterGateway(name string, gateway PaymentGateway) {
	s.gateways[name] = gateway
}

func (s *Service) ProcessPayment(ctx context.Context, gatewayName string, req PaymentRequest) (*PaymentResponse, error) {

	gateway, exists := s.gateways[gatewayName]
	if !exists {
		return nil, fmt.Errorf("gateway %s not registered", gatewayName)
	}

	return gateway.ProcessPayment(ctx, req)

}

func (s *Service) Refund(ctx context.Context, gatewayName string, transactionId string, amount int64) (*RefundResponse, error) {
	
	gateway, exists := s.gateways[gatewayName]
	if !exists {
		return nil, fmt.Errorf("gateway %s not registered", gatewayName)
	}

	return gateway.RefundPayment(ctx, transactionId, amount)

}

func (s *Service) GetTransaction(ctx context.Context, gatewayName string, transactionId string) (*Transaction, error) {

	gateway, exists := s.gateways[gatewayName]
	if !exists {
		return nil, fmt.Errorf("gateway %s not registered", gatewayName)
	}

	return gateway.GetTransaction(ctx, transactionId)

}