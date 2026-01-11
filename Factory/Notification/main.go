package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pranay999000/Notification-Factory/internal/notification"
	"github.com/pranay999000/Notification-Factory/pkg/config"
)

func main() {

	cfg := config.Load()
	service := notification.NewService(cfg)
	ctx := context.Background()

	notifications := []struct{
		typ			notification.Type
		recipient	string
		message		string
	}{
		{ notification.TypeEmail, "user@example.com", "Welcome to Factory Pattern" },
		{ notification.TypeSMS, "+919876543210", "Your verification code is 12345" },
		{ notification.TypePush, "device-token-asc", "You have a new message" },
		{ notification.TypeSlack, "#general", "Deployment Complete" },
	}

	for _, n := range notifications {
		if err := service.Send(ctx, n.typ, n.recipient, n.message); err != nil {
			log.Printf("Error: %v\n", err)
		}
	}

	fmt.Println("\nAll notifications sent successfully!")

}