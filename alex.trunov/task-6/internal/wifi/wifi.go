// Package wifi получает адреса сетевых интерфейсов.
package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

// WiFi описывает источник сетевых интерфейсов.
type WiFi interface {
	Interfaces() ([]*wifi.Interface, error)
}

// Service получает адреса сетевых интерфейсов через источник WiFi.
type Service struct {
	WiFi WiFi
}

// New создаёт Service поверх переданного источника интерфейсов.
func New(wifi WiFi) Service {
	return Service{WiFi: wifi}
}

// GetAddresses возвращает MAC-адреса всех сетевых интерфейсов.
func (service Service) GetAddresses() ([]net.HardwareAddr, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list interfaces: %w", err)
	}

	addrs := make([]net.HardwareAddr, 0, len(interfaces))

	for _, iface := range interfaces {
		addrs = append(addrs, iface.HardwareAddr)
	}

	return addrs, nil
}
