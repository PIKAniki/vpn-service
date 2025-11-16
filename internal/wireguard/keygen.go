package wireguard

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/curve25519"
)

// KeyPair представляет пару ключей WireGuard
type KeyPair struct {
	PrivateKey string // Base64 encoded
	PublicKey  string // Base64 encoded
}

// GenerateKeyPair генерирует новую пару ключей WireGuard
func GenerateKeyPair() (*KeyPair, error) {
	// Генерируем 32 случайных байта для приватного ключа
	privateKey := make([]byte, 32)
	if _, err := rand.Read(privateKey); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Применяем curve25519 clamping (как это делает wg genkey)
	privateKey[0] &= 248
	privateKey[31] &= 127
	privateKey[31] |= 64

	// Вычисляем публичный ключ из приватного
	publicKey, err := curve25519.X25519(privateKey, curve25519.Basepoint)
	if err != nil {
		return nil, fmt.Errorf("failed to derive public key: %w", err)
	}

	return &KeyPair{
		PrivateKey: base64.StdEncoding.EncodeToString(privateKey),
		PublicKey:  base64.StdEncoding.EncodeToString(publicKey),
	}, nil
}

// ValidatePublicKey проверяет валидность публичного ключа
func ValidatePublicKey(key string) error {
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(decoded) != 32 {
		return fmt.Errorf("public key must be 32 bytes, got %d", len(decoded))
	}

	return nil
}

// ValidatePrivateKey проверяет валидность приватного ключа
func ValidatePrivateKey(key string) error {
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return fmt.Errorf("invalid base64 encoding: %w", err)
	}

	if len(decoded) != 32 {
		return fmt.Errorf("private key must be 32 bytes, got %d", len(decoded))
	}

	return nil
}

// DerivePublicKey вычисляет публичный ключ из приватного
func DerivePublicKey(privateKeyBase64 string) (string, error) {
	privateKey, err := base64.StdEncoding.DecodeString(privateKeyBase64)
	if err != nil {
		return "", fmt.Errorf("invalid private key encoding: %w", err)
	}

	if len(privateKey) != 32 {
		return "", fmt.Errorf("private key must be 32 bytes")
	}

	publicKey, err := curve25519.X25519(privateKey, curve25519.Basepoint)
	if err != nil {
		return "", fmt.Errorf("failed to derive public key: %w", err)
	}

	return base64.StdEncoding.EncodeToString(publicKey), nil
}
