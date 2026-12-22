package plaid

import (
	"fmt"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/app/facades"
)

func EncryptAccessToken(plain string) (string, error) {
	if plain == "" {
		return "", fmt.Errorf("access token is empty")
	}
	encrypted, err := facades.Crypt().EncryptString(plain)
	if err != nil {
		return "", fmt.Errorf("encrypt access token: %w", err)
	}
	return encrypted, nil
}

func DecryptAccessToken(encrypted string) (string, error) {
	if encrypted == "" {
		return "", fmt.Errorf("encrypted access token is empty")
	}
	plain, err := facades.Crypt().DecryptString(encrypted)
	if err != nil {
		return "", fmt.Errorf("decrypt access token: %w", err)
	}
	return plain, nil
}