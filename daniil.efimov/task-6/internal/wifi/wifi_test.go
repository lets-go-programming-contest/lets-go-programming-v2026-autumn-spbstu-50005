package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "github.com/EfimovDD06/task-6/internal/wifi"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

var errDenied = errors.New("access denied")

func homeAndGuest() []*wifi.Interface {
	return []*wifi.Interface{
		{Name: "wlan-home", HardwareAddr: net.HardwareAddr{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01}},
		{Name: "wlan-guest", HardwareAddr: net.HardwareAddr{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02}},
	}
}

func TestNamesList(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(homeAndGuest(), nil).Once()

	names, err := mywifi.New(handle).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan-home", "wlan-guest"}, names)
}

func TestNamesNothing(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	names, err := mywifi.New(handle).GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
}

func TestNamesFailure(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errDenied).Once()

	names, err := mywifi.New(handle).GetNames()

	require.ErrorIs(t, err, errDenied)
	require.ErrorContains(t, err, "list wifi interfaces")
	require.Nil(t, names)
}

func TestAddressesList(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(homeAndGuest(), nil).Once()

	addrs, err := mywifi.New(handle).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{
		{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01},
		{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02},
	}, addrs)
}

func TestAddressesNothing(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	addrs, err := mywifi.New(handle).GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addrs)
}

func TestAddressesFailure(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errDenied).Once()

	addrs, err := mywifi.New(handle).GetAddresses()

	require.ErrorIs(t, err, errDenied)
	require.ErrorContains(t, err, "list wifi interfaces")
	require.Nil(t, addrs)
}
