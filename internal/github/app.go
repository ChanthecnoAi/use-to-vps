package github

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

type Config struct {
	AppID          int64
	ClientID       string
	ClientSecret   string
	PrivateKeyPath string
	AppSlug        string
	BaseURL        string
	FrontendURL    string
	WebhookSecret  string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	appID, err := strconv.ParseInt(os.Getenv("GITHUB_APP_ID"), 10, 64)
	if err != nil || appID <= 0 {
		return nil, fmt.Errorf("GITHUB_APP_ID tidak valid")
	}

	config := &Config{
		AppID:          appID,
		ClientID:       os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret:   os.Getenv("GITHUB_CLIENT_SECRET"),
		PrivateKeyPath: os.Getenv("GITHUB_PRIVATE_KEY_PATH"),
		AppSlug:        os.Getenv("GITHUB_APP_SLUG"),
		BaseURL:        os.Getenv("APP_BASE_URL"),
		FrontendURL:    os.Getenv("FRONTEND_URL"),
		WebhookSecret:  os.Getenv("GITHUB_WEBHOOK_SECRET"),
	}

	if config.PrivateKeyPath == "" {
		return nil, fmt.Errorf("GITHUB_PRIVATE_KEY_PATH belum diatur")
	}

	if config.AppSlug == "" {
		return nil, fmt.Errorf("GITHUB_APP_SLUG belum diatur")
	}

	if config.BaseURL == "" {
		return nil, fmt.Errorf("APP_BASE_URL belum diatur")
	}

	return config, nil
}

func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca private key: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("format private key PEM tidak valid")
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("gagal memproses private key: %w", err)
	}

	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key bukan RSA")
	}

	return key, nil
}

func GenerateAppJWT(config *Config) (string, error) {
	privateKey, err := LoadPrivateKey(config.PrivateKeyPath)
	if err != nil {
		return "", err
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": strconv.FormatInt(config.AppID, 10),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("gagal membuat GitHub App JWT: %w", err)
	}

	return signedToken, nil
}
