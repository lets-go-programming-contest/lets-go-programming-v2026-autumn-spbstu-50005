package wifi_test

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

import (
	"errors"
	"net"
	"testing"

	mdlayher "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/RukavitsynVladimir/task-6/internal/wifi"
)

var errNoInterfaces = errors.New("cannot list interfaces")

func parseMAC(t *testing.T, text string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(text)
	require.NoError(t, err)

	return addr
}

func sampleInterfaces(t *testing.T) []*mdlayher.Interface {
	t.Helper()

	return []*mdlayher.Interface{
		{Index: 1, Name: "wlan0", HardwareAddr: parseMAC(t, "00:1a:2b:3c:4d:5e")},
		{Index: 2, Name: "wlan1", HardwareAddr: parseMAC(t, "de:ad:be:ef:00:01")},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("returns hardware addresses", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(sampleInterfaces(t), nil).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{
			parseMAC(t, "00:1a:2b:3c:4d:5e"),
			parseMAC(t, "de:ad:be:ef:00:01"),
		}, addrs)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdlayher.Interface{}, nil).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.NoError(t, err)
		require.Empty(t, addrs)
	})

	t.Run("source fails", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, errNoInterfaces).Once()

		addrs, err := wifi.New(handle).GetAddresses()

		require.ErrorIs(t, err, errNoInterfaces)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("returns names", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(sampleInterfaces(t), nil).Once()

		names, err := wifi.New(handle).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*mdlayher.Interface{}, nil).Once()

		names, err := wifi.New(handle).GetNames()

		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("source fails", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, errNoInterfaces).Once()

		names, err := wifi.New(handle).GetNames()

		require.ErrorIs(t, err, errNoInterfaces)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, names)
	})
}
