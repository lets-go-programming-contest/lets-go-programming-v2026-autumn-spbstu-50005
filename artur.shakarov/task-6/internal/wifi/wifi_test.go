package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/murderggg/task-6/internal/wifi"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}
	fixtures := []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: first},
		{Name: "wlan1", HardwareAddr: second},
	}

	testInterfaces(t, fixtures, []net.HardwareAddr{first, second}, service.WiFiService.GetAddresses)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	fixtures := []*wifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}}
	testInterfaces(t, fixtures, []string{"wlan0", "wlan1"}, service.WiFiService.GetNames)
}

func testInterfaces[T any](
	t *testing.T,
	fixtures []*wifi.Interface,
	want []T,
	run func(service.WiFiService) ([]T, error),
) {
	t.Helper()

	t.Run("interfaces", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(fixtures, nil).Once()

		got, err := run(service.New(handle))
		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("empty", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, nil).Once()

		got, err := run(service.New(handle))
		require.NoError(t, err)
		require.Equal(t, []T{}, got)
	})

	t.Run("error", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return(nil, errInterfacesUnavailable).Once()

		got, err := run(service.New(handle))
		require.ErrorIs(t, err, errInterfacesUnavailable)
		require.ErrorContains(t, err, "getting interfaces:")
		require.Nil(t, got)
	})
}
