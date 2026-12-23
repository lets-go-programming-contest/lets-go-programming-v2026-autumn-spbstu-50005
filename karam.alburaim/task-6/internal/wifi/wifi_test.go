package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/karam0909/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errNoDevice = errors.New("no wifi device")

func parseMAC(t *testing.T, value string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(value)
	require.NoError(t, err)

	return addr
}

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)

	service := wifi.New(handle)

	require.Same(t, handle, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("two interfaces", func(t *testing.T) {
		t.Parallel()

		first := parseMAC(t, "00:11:22:33:44:55")
		second := parseMAC(t, "aa:bb:cc:dd:ee:ff")

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdwifi.Interface{
			{Name: "wlan0", HardwareAddr: first},
			{Name: "wlan1", HardwareAddr: second},
		}, nil).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addrs)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdwifi.Interface{}, nil).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.NoError(t, err)
		require.Empty(t, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, errNoDevice).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.ErrorIs(t, err, errNoDevice)
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("two interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdwifi.Interface{
			{Name: "wlan0", HardwareAddr: parseMAC(t, "00:11:22:33:44:55")},
			{Name: "wlp2s0", HardwareAddr: parseMAC(t, "aa:bb:cc:dd:ee:ff")},
		}, nil).Once()

		names, err := wifi.New(handle).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlp2s0"}, names)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdwifi.Interface{}, nil).Once()

		names, err := wifi.New(handle).GetNames()

		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, errNoDevice).Once()

		names, err := wifi.New(handle).GetNames()

		require.ErrorIs(t, err, errNoDevice)
		require.Nil(t, names)
	})
}
