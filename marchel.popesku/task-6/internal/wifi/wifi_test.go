package wifi_test

//go:generate go run github.com/vektra/mockery/v2@v2.43.2 --name WiFiHandle --testonly --outpkg wifi_test --output .

import (
	"errors"
	"net"
	"testing"

	servicewifi "github.com/Haist-PM/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

func TestWiFiLists(t *testing.T) {
	t.Parallel()

	firstAddress := net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddress := net.HardwareAddr{0x02, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE}
	cases := []struct {
		name       string
		interfaces []*wifi.Interface
		addresses  []net.HardwareAddr
		names      []string
	}{
		{
			name: "preserves interface order",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: firstAddress},
				{Name: "wlan0", HardwareAddr: secondAddress},
			},
			addresses: []net.HardwareAddr{firstAddress, secondAddress},
			names:     []string{"wlan1", "wlan0"},
		},
		{
			name:      "no interfaces",
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, nil).Twice()
			service := servicewifi.New(handle)

			names, err := service.GetNames()
			require.NoError(t, err)
			require.Equal(t, tc.names, names)

			addresses, err := service.GetAddresses()
			require.NoError(t, err)
			require.Equal(t, tc.addresses, addresses)
		})
	}
}

func TestWiFiInterfacesError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errInterfacesUnavailable).Twice()
	service := servicewifi.New(handle)

	names, err := service.GetNames()
	require.ErrorIs(t, err, errInterfacesUnavailable)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, names)

	addresses, err := service.GetAddresses()
	require.ErrorIs(t, err, errInterfacesUnavailable)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, addresses)
}
