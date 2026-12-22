package wifi_test

import (
	"errors"
	"net"
	"testing"

	service "task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces failure")

func buildService(t *testing.T, list []*wifi.Interface, err error) service.WiFiService {
	t.Helper()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(list, err).Once()

	return service.New(handle)
}

func TestWiFiService_GetAddresses_OK(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}
	second := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x03}

	got, err := buildService(t,
		[]*wifi.Interface{
			{Name: "wlan0", HardwareAddr: first},
			{Name: "wlan1", HardwareAddr: second},
		},
		nil,
	).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, got)
}

func TestWiFiService_GetAddresses_Empty(t *testing.T) {
	t.Parallel()

	got, err := buildService(t, nil, nil).GetAddresses()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestWiFiService_GetAddresses_Error(t *testing.T) {
	t.Parallel()

	got, err := buildService(t, nil, errInterfaces).GetAddresses()

	require.ErrorIs(t, err, errInterfaces)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, got)
}

func TestWiFiService_GetNames_OK(t *testing.T) {
	t.Parallel()

	got, err := buildService(t,
		[]*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		},
		nil,
	).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, got)
}

func TestWiFiService_GetNames_Empty(t *testing.T) {
	t.Parallel()

	got, err := buildService(t, nil, nil).GetNames()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestWiFiService_GetNames_Error(t *testing.T) {
	t.Parallel()

	got, err := buildService(t, nil, errInterfaces).GetNames()

	require.ErrorIs(t, err, errInterfaces)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, got)
}
