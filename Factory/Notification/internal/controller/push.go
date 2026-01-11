package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/Notification-Factory/pkg/config"
)

type PushNotification struct {
	config		config.PushConfig
}

func NewPushNotification(cfg config.PushConfig) *PushNotification {
	return &PushNotification{
		config: cfg,
	}
}

func (p *PushNotification) Validate(recipient string) error {
	if recipient == "" {
		return fmt.Errorf("")
	}

	return nil
}

func (p *PushNotification) Send(context context.Context, recipient string, message string) error {
	if err := p.Validate(recipient); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	fmt.Printf("[PUSH] Sending to device %s\n", recipient)
	fmt.Printf("[PUSH] Message %s\n", message)

	select {
	case <- time.After(100 * time.Millisecond):
		return nil
	case <- context.Done():
		return context.Err()
	}
}