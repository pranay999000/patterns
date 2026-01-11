package notification

import "context"

type Notification interface {
	Send(ctx context.Context, recipient string, message string) error
	Validate(recipient string) error
}

type Type string

const (
	TypeEmail	Type = "email"
	TypeSMS		Type = "sms"
	TypePush	Type = "push"
	TypeSlack	Type = "slack"
)