package wireguard

import (
	"fmt"
	"strings"

	"github.com/PIKAniki/vpn-service/internal/domain"
)

// ClientConfig генерирует .conf файл для клиента WireGuard
func GenerateClientConfig(device *domain.Device, server *domain.Server, privateKey string, dns []string, mtu int, keepalive int) string {
	var sb strings.Builder

	// [Interface] секция
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", privateKey))
	sb.WriteString(fmt.Sprintf("Address = %s\n", device.AssignedIP))

	if len(dns) > 0 {
		sb.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(dns, ", ")))
	}

	if mtu > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", mtu))
	}

	sb.WriteString("\n")

	// [Peer] секция (VPN сервер)
	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", server.PublicKey))
	sb.WriteString(fmt.Sprintf("Endpoint = %s\n", server.Endpoint))
	sb.WriteString("AllowedIPs = 0.0.0.0/0, ::/0\n") // Весь трафик через VPN

	if keepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", keepalive))
	}

	return sb.String()
}

// ServerPeerConfig генерирует конфиг для добавления пира на сервер
func GenerateServerPeerConfig(device *domain.Device) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Device: %s (User: %s)\n", device.Name, device.UserID))
	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", device.WireGuardPublicKey))
	sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", device.AssignedIP))

	return sb.String()
}

// ServerConfig генерирует полный конфиг для wg0.conf на сервере
func GenerateServerConfig(server *domain.Server, serverPrivateKey string, devices []*domain.Device) string {
	var sb strings.Builder

	// [Interface] секция
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("Address = %s\n", getServerIP(server.Subnet)))
	sb.WriteString(fmt.Sprintf("ListenPort = %d\n", server.ListenPort))
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", serverPrivateKey))
	sb.WriteString("\n")

	// PostUp/PostDown правила для iptables
	sb.WriteString("# iptables rules\n")
	sb.WriteString("PostUp = iptables -A FORWARD -i wg0 -j ACCEPT; iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE\n")
	sb.WriteString("PostDown = iptables -D FORWARD -i wg0 -j ACCEPT; iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE\n")
	sb.WriteString("\n")

	// Добавляем всех пиров (клиентов)
	for _, device := range devices {
		if !device.IsActive {
			continue
		}
		sb.WriteString(fmt.Sprintf("# Device: %s (User: %s)\n", device.Name, device.UserID))
		sb.WriteString("[Peer]\n")
		sb.WriteString(fmt.Sprintf("PublicKey = %s\n", device.WireGuardPublicKey))
		sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", device.AssignedIP))
		sb.WriteString("\n")
	}

	return sb.String()
}

// getServerIP возвращает первый IP из подсети для сервера
// Например, для 10.8.0.0/24 вернет 10.8.0.1/24
func getServerIP(subnet string) string {
	// Простая логика: заменяем последний октет на 1
	parts := strings.Split(subnet, ".")
	if len(parts) == 4 {
		parts[3] = "1" + strings.SplitN(parts[3], "/", 2)[1]
		return strings.Join(parts, ".")
	}
	return subnet
}
