package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/Manicen/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

const (
	macFirst     = "00:11:22:33:44:55"
	macSecond    = "aa:bb:cc:dd:ee:ff"
	ifacePrefix  = "wlan"
	methodIfaces = "Interfaces"
)

var errExpectedWiFi = errors.New("ExpectedError")

type stubWiFi struct {
	ifaces []*mdwifi.Interface
	err    error
	calls  int
}

func (s *stubWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	s.calls++

	return s.ifaces, s.err
}

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func mockIfaces(addrs []string) []*mdwifi.Interface {
	interfaces := make([]*mdwifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &mdwifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("%s%d", ifacePrefix, i),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testTable := []rowTestSysInfo{
		{
			addrs:       []string{macFirst, macSecond},
			errExpected: nil,
		},
		{
			addrs:       nil,
			errExpected: errExpectedWiFi,
		},
	}

	for i, row := range testTable {
		client := &stubWiFi{
			ifaces: mockIfaces(row.addrs),
			err:    row.errExpected,
			calls:  0,
		}

		wifiService := wifi.WiFiService{WiFi: client}
		actualAddrs, err := wifiService.GetAddresses()

		require.Equal(t, 1, client.calls, "row: %d", i)

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, actualAddrs, "row: %d", i)

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, parseMACs(row.addrs), actualAddrs, "row: %d", i)
	}
}
