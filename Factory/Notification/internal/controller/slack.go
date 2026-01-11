package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/pranay999000/Notification-Factory/pkg/config"
)

type SlackNotification struct {
	config		config.SlackConfig
}

func NewSlackNotification(cfg config.SlackConfig) *SlackNotification {
	return &SlackNotification{
		config: cfg,
	}
}

func (s *SlackNotification) Validate(recipient string) error {
	if recipient == "" {
		return fmt.Errorf("webhook url cannot be empty")
	}

	return nil
}

func (s *SlackNotification) Send(context context.Context, recipient string, message string) error {
	if err := s.Validate(recipient); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	fmt.Printf("[Slack] Sending to channel %s\n", recipient)
	fmt.Printf("[Slack] Message %s\n", message)

	select {
	case <- time.After(100 * time.Millisecond):
		return nil
	case <- context.Done():
		return context.Err()
	}
}