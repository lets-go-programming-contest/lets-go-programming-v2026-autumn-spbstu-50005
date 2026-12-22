package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFiHandle
}

func New(wifi WiFiHandle) WiFiService {
	return WiFiService{WiFi: wifi}
}

func (service WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	ifaces, err := service.fetchInterfaces()
	if err != nil {
		return nil, err
	}

	result := make([]net.HardwareAddr, 0, len(ifaces))

	for _, iface := range ifaces {
		result = append(result, iface.HardwareAddr)
	}

	return result, nil
}

func (service WiFiService) GetNames() ([]string, error) {
	ifaces, err := service.fetchInterfaces()
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(ifaces))

	for _, iface := range ifaces {
		result = append(result, iface.Name)
	}

	return result, nil
}

func (service WiFiService) fetchInterfaces() ([]*wifi.Interface, error) {
	ifaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list wifi interfaces: %w", err)
	}

	return ifaces, nil
}
