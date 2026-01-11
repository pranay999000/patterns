package notification

import (
	"fmt"

	controller "github.com/pranay999000/Notification-Factory/internal/controller"
	"github.com/pranay999000/Notification-Factory/pkg/config"
)

func Factory(notificationType Type, cfg *config.Config) (Notification, error) {
	switch notificationType {
	case TypeEmail:
		return controller.NewEmailNotification(cfg.SMTP), nil
	case TypeSMS:
		return controller.NewSMSNotification(cfg.SMS), nil
	case TypePush:
		return controller.NewPushNotification(cfg.Push), nil
	case TypeSlack:
		return controller.NewSlackNotification(cfg.Slack), nil
	default:
		return nil, fmt.Errorf("unsupported notification type: %s", notificationType)
	}
}
