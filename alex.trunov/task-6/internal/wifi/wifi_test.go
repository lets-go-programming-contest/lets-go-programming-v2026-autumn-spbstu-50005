package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	myWifi "github.com/AlEx-Truno/task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errTest = errors.New("ExpectedError")

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testTable := []rowTestSysInfo{
		{
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			errExpected: errTest,
		},
		{
			addrs: []string{"00:11:22:33:44:55", "not-a-mac"},
		},
	}

	for i, row := range testTable {
		mockWifi := NewWiFi(t)
		wifiService := myWifi.New(mockWifi)

		mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected).Once()

		actualAddrs, err := wifiService.GetAddresses()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %v, actual error: %v", i, row.errExpected, err)
			require.Nil(t, actualAddrs, "row: %d, addrs must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, parseMACs(row.addrs), actualAddrs,
			"row: %d, expected addrs: %s, actual addrs: %s", i, parseMACs(row.addrs), actualAddrs)
	}
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFi(t)
	mockWifi.On("Interfaces").Return(nil, nil).Once()

	addrs, err := myWifi.New(mockWifi).GetAddresses()
	require.NoError(t, err)
	require.Empty(t, addrs)
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			interfaces = append(interfaces, &wifi.Interface{
				Index:        i + 1,
				Name:         fmt.Sprintf("eth%d", i+1),
				HardwareAddr: nil,
			})

			continue
		}

		interfaces = append(interfaces, &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		})
	}

	return interfaces
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
