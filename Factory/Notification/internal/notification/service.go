package notification

import (
	"context"
	"fmt"

	"github.com/pranay999000/Notification-Factory/pkg/config"
)

type Service struct {
	config		*config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{config: cfg}
}

func (s *Service) Send(ctx context.Context, notificationType Type, recipient string, message string) error {
	ctx, cancel := context.WithTimeout(ctx, s.config.Timeout)
	defer cancel()

	notification, err := Factory(notificationType, s.config)

	if err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}

	if err := notification.Send(ctx, recipient, message); err != nil {
		return fmt.Errorf("failed to send %s notification: %w", notificationType, err)
	}

	return nil

}