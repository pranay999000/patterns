package config

type StripeConfig struct {
	SecretKey		string
	PublishableKey	string
}

type PayPalConfig struct {
	ClientID		string
	ClientSecret	string
	Environment		string
}

type SquareConfig struct {
	AccessToken		string
	LocationID		string
}

type Config struct {
	Stripe			StripeConfig
	PayPal			PayPalConfig
	Square			SquareConfig
}

func Load() *Config {
	return &Config{
		Stripe: StripeConfig{
			SecretKey:      "sk_test_stripe_key",
			PublishableKey: "pk_test_stripe_key",
		},
		PayPal: PayPalConfig{
			ClientID:     "paypal_client_id",
			ClientSecret: "paypal_secret",
			Environment:  "sandbox",
		},
		Square: SquareConfig{
			AccessToken: "square_access_token",
			LocationID:  "square_location_id",
		},
	}
}