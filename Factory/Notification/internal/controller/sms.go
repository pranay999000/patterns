package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/Notification-Factory/pkg/config"
)

type SMSNotification struct {
	config		config.SMSConfig
}

func NewSMSNotification(cfg config.SMSConfig) *SMSNotification {
	return &SMSNotification{
		config: cfg,
	}
}

func (s *SMSNotification) Validate(recipient string) error {
	if recipient == "" {
		return fmt.Errorf("phone number cannot be empty")
	}

	return nil
}

func (s *SMSNotification) Send(context context.Context, recipient string, message string) error {
	if err := s.Validate(recipient); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	fmt.Printf("[SMS] Sending to %s via %s\n", recipient, s.config.Provider)
	fmt.Printf("[SMS] Message %s\n", message)

	select {
	case <- time.After(100 * time.Millisecond):
		return nil
	case <- context.Done():
		return context.Err()
	}
}