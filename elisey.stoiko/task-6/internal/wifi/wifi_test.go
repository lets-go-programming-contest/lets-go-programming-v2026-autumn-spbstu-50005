package wifi_test

import (
	"io/fs"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	servicewifi "github.com/estoiko/task-6/internal/wifi"
)

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	interfaces := []*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}
	client := NewWiFiHandle(t)
	client.On("Interfaces").Return(interfaces, nil).Once()

	names, err := servicewifi.New(client).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 3}
	interfaces := []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: first},
		{Name: "wlan1", HardwareAddr: second},
	}
	client := NewWiFiHandle(t)
	client.On("Interfaces").Return(interfaces, nil).Once()

	addresses, err := servicewifi.New(client).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestWiFiService_EmptyInterfaces(t *testing.T) {
	t.Parallel()

	namesClient := NewWiFiHandle(t)
	namesClient.On("Interfaces").Return(nil, nil).Once()
	names, err := servicewifi.New(namesClient).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, names)

	addressesClient := NewWiFiHandle(t)
	addressesClient.On("Interfaces").Return(nil, nil).Once()
	addresses, err := servicewifi.New(addressesClient).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, addresses)
}

func TestWiFiService_InterfaceError(t *testing.T) {
	t.Parallel()

	wantErr := fs.ErrPermission

	namesClient := NewWiFiHandle(t)
	namesClient.On("Interfaces").Return(nil, wantErr).Once()
	names, err := servicewifi.New(namesClient).GetNames()
	require.ErrorIs(t, err, wantErr)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, names)

	addressesClient := NewWiFiHandle(t)
	addressesClient.On("Interfaces").Return(nil, wantErr).Once()
	addresses, err := servicewifi.New(addressesClient).GetAddresses()
	require.ErrorIs(t, err, wantErr)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, addresses)
}
