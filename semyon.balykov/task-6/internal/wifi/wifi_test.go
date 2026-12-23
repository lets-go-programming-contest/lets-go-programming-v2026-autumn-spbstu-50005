package wifi_test

import (
	"io/fs"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	servicewifi "github.com/sbalyk/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x01}
	second := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x02}

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		names      []string
		addresses  []net.HardwareAddr
	}{
		{
			name: "keep interface order",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: first},
			},
			names:     []string{"wlan1", "wlan0"},
			addresses: []net.HardwareAddr{second, first},
		},
		{
			name:       "no interfaces",
			interfaces: nil,
			names:      []string{},
			addresses:  []net.HardwareAddr{},
		},
		{
			name:       "missing hardware address",
			interfaces: []*wifi.Interface{{Name: "wlan0"}},
			names:      []string{"wlan0"},
			addresses:  []net.HardwareAddr{nil},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client := NewWiFiHandle(t)
			client.On("Interfaces").Return(test.interfaces, nil).Twice()
			service := servicewifi.New(client)

			names, err := service.GetNames()
			require.NoError(t, err)
			require.Equal(t, test.names, names)

			addresses, err := service.GetAddresses()
			require.NoError(t, err)
			require.Equal(t, test.addresses, addresses)
		})
	}
}

func TestInterfacesError(t *testing.T) {
	t.Parallel()

	client := NewWiFiHandle(t)
	client.On("Interfaces").Return(nil, fs.ErrPermission).Twice()
	service := servicewifi.New(client)

	names, err := service.GetNames()
	require.ErrorIs(t, err, fs.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, names)

	addresses, err := service.GetAddresses()
	require.ErrorIs(t, err, fs.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, addresses)
}
