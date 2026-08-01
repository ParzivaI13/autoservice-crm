package config

import "os"

// GetEnv returns the value of an environment variable or a fallback default.
func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// JWTSecret returns the signing key for JWT tokens.
func JWTSecret() []byte {
	return []byte(GetEnv("JWT_SECRET", "super-secret-key"))
}

// StripeSecretKey returns the Stripe API secret key.
func StripeSecretKey() string {
	return GetEnv("STRIPE_SECRET_KEY", "")
}
