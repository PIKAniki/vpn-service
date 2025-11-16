package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID              uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	PasswordHash    string    `json:"-"` // Не возвращаем в JSON
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	IsActive        bool      `json:"is_active"`
	IsEmailVerified bool      `json:"is_email_verified"`
}

type SubscriptionPlan struct {
	ID               uuid.UUID              `json:"id"`
	Name             string                 `json:"name"`
	PriceMonthly     float64                `json:"price_monthly"`
	MaxDevices       int                    `json:"max_devices"`
	BandwidthLimitGB *int                   `json:"bandwidth_limit_gb,omitempty"`
	Features         map[string]interface{} `json:"features"`
	IsActive         bool                   `json:"is_active"`
	CreatedAt        time.Time              `json:"created_at"`
}

type Subscription struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	PlanID    uuid.UUID `json:"plan_id"`
	Status    string    `json:"status"` // active, expired, cancelled, trial
	StartedAt time.Time `json:"started_at"`
	ExpiresAt time.Time `json:"expires_at"`
	AutoRenew bool      `json:"auto_renew"`
	CreatedAt time.Time `json:"created_at"`

	// Joined data
	Plan *SubscriptionPlan `json:"plan,omitempty"`
}

type Server struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Location     string    `json:"location"`
	PublicKey    string    `json:"public_key"`
	Endpoint     string    `json:"endpoint"`
	ListenPort   int       `json:"listen_port"`
	Subnet       string    `json:"subnet"`
	IsActive     bool      `json:"is_active"`
	MaxPeers     int       `json:"max_peers"`
	CurrentPeers int       `json:"current_peers"`
	CreatedAt    time.Time `json:"created_at"`
}

type Device struct {
	ID                     uuid.UUID  `json:"id"`
	UserID                 uuid.UUID  `json:"user_id"`
	ServerID               uuid.UUID  `json:"server_id"`
	Name                   string     `json:"name"`
	WireGuardPublicKey     string     `json:"wireguard_public_key"`
	WireGuardPrivateKeyEnc string     `json:"-"` // Не возвращаем в API
	AssignedIP             string     `json:"assigned_ip"`
	LastHandshake          *time.Time `json:"last_handshake,omitempty"`
	BytesSent              int64      `json:"bytes_sent"`
	BytesReceived          int64      `json:"bytes_received"`
	IsActive               bool       `json:"is_active"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	// Joined data
	Server *Server `json:"server,omitempty"`
}

type Payment struct {
	ID             uuid.UUID              `json:"id"`
	UserID         uuid.UUID              `json:"user_id"`
	SubscriptionID *uuid.UUID             `json:"subscription_id,omitempty"`
	Amount         float64                `json:"amount"`
	Currency       string                 `json:"currency"`
	Status         string                 `json:"status"` // pending, completed, failed, refunded
	PaymentMethod  string                 `json:"payment_method"`
	ExternalID     string                 `json:"external_id,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
}

// DTOs for API requests/responses

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      *User     `json:"user"`
}

type CreateDeviceRequest struct {
	Name     string     `json:"name" binding:"required,min=1,max=100"`
	ServerID *uuid.UUID `json:"server_id,omitempty"` // Опционально, иначе выбираем дефолтный сервер
}

type DeviceConfigResponse struct {
	Device     *Device `json:"device"`
	ConfigFile string  `json:"config_file"`       // Готовый .conf для скачивания
	QRCode     string  `json:"qr_code,omitempty"` // Base64 QR-код (опционально)
}
