package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Encryption EncryptionConfig
	WireGuard  WireGuardConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type EncryptionConfig struct {
	Key string // 32-byte hex key for AES-256-GCM
}

type WireGuardConfig struct {
	Subnet              string
	ServerPublicKey     string
	Endpoint            string
	ListenPort          int
	DNS                 []string
	MTU                 int
	PersistentKeepalive int
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "vpnuser"),
			Password: getEnv("DB_PASSWORD", "vpnpassword"),
			DBName:   getEnv("DB_NAME", "vpndb"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "change-this-secret-in-production"),
			Expiration: 24 * time.Hour, // 24 часа
		},
		Encryption: EncryptionConfig{
			Key: getEnv("ENCRYPTION_KEY", ""),
		},
		WireGuard: WireGuardConfig{
			Subnet:              getEnv("WIREGUARD_SUBNET", "10.8.0.0/24"),
			ServerPublicKey:     getEnv("WIREGUARD_SERVER_PUBLIC_KEY", ""),
			Endpoint:            getEnv("WIREGUARD_ENDPOINT", "localhost:51820"),
			ListenPort:          getEnvAsInt("WIREGUARD_LISTEN_PORT", 51820),
			DNS:                 []string{"1.1.1.1", "8.8.8.8"},
			MTU:                 1420,
			PersistentKeepalive: 25,
		},
	}

	// Валидация критичных параметров
	if cfg.JWT.Secret == "change-this-secret-in-production" {
		return nil, fmt.Errorf("JWT_SECRET must be set in production")
	}

	if cfg.Encryption.Key == "" {
		return nil, fmt.Errorf("ENCRYPTION_KEY must be set (32-byte hex string)")
	}

	if len(cfg.Encryption.Key) != 64 { // 32 bytes в hex = 64 символа
		return nil, fmt.Errorf("ENCRYPTION_KEY must be 64 hex characters (32 bytes)")
	}

	return cfg, nil
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
