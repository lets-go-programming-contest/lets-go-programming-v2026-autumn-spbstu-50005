// Package wifi получает адреса и имена сетевых интерфейсов.
package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

// WiFiHandle описывает источник сетевых интерфейсов.
type WiFiHandle interface { //nolint:revive // имя интерфейса задано предоставленным кодом
	Interfaces() ([]*wifi.Interface, error)
}

// WiFiService получает данные сетевых интерфейсов через WiFiHandle.
type WiFiService struct { //nolint:revive // имя типа задано предоставленным кодом
	WiFi WiFiHandle
}

// New создаёт WiFiService поверх переданного источника интерфейсов.
func New(wifi WiFiHandle) WiFiService {
	return WiFiService{WiFi: wifi}
}

// GetAddresses возвращает MAC-адреса всех сетевых интерфейсов.
func (service WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	addrs := make([]net.HardwareAddr, 0, len(interfaces))

	for _, iface := range interfaces {
		addrs = append(addrs, iface.HardwareAddr)
	}

	return addrs, nil
}

// GetNames возвращает имена всех сетевых интерфейсов.
func (service WiFiService) GetNames() ([]string, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	names := make([]string, 0, len(interfaces))

	for _, iface := range interfaces {
		names = append(names, iface.Name)
	}

	return names, nil
}
