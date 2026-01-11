package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/Notification-Factory/pkg/config"
)

type EmailNotification struct {
	config config.SMTPConfig
}

func NewEmailNotification(cfg config.SMTPConfig) *EmailNotification {
	return &EmailNotification{config: cfg}
}

func (e *EmailNotification) Validate(recipient string) error {
	if recipient == "" {
		return fmt.Errorf("email recipient cannot be empty")
	}
	return nil
}

func (e *EmailNotification) Send(ctx context.Context, recipient string, message string) error {
	if err := e.Validate(recipient); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	fmt.Printf("[EMAIL] Sending to %s via %s:%d\n", recipient, e.config.Host, e.config.Port)
	fmt.Printf("[EMAIL] Message %s\n", message)

	select {
	case <-time.After(100 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
