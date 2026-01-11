package config

import "time"

type SMTPConfig struct {
	Host		string
	Port		int
	User		string
	Password	string
}

type SMSConfig struct {
	APIKey		string
	Provider	string
}

type PushConfig struct {
	APIKey		string
}

type SlackConfig struct {
	WebhookURL	string
}

type Config struct {
	SMTP		SMTPConfig
	SMS			SMSConfig
	Push		PushConfig
	Slack		SlackConfig
	Timeout		time.Duration
}

func Load() *Config {
	return &Config{
		SMTP: SMTPConfig{
			Host: 		"smtp.example.com",
			Port: 		587,
			User: 		"user@example.com",
			Password: 	"password",
		},
		SMS: SMSConfig{
			APIKey: "sms-api-key",
			Provider: "Twilio",
		},
		Push: PushConfig{
			APIKey: "push-api-key",
		},
		Slack: SlackConfig{
			WebhookURL: "https://slack.com/webhook",
		},
		Timeout: 5 * time.Second,
	}
}