package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	servicewifi "github.com/Matvei-Babushkin/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

const (
	firstMAC   = "02:00:00:00:00:01"
	secondMAC  = "02:00:00:00:00:02"
	firstName  = "wlan0"
	secondName = "wlan1"
)

var errInterfaces = errors.New("interfaces unavailable")

type wifiCase struct {
	name       string
	interfaces []*wifi.Interface
	addresses  []net.HardwareAddr
	names      []string
	err        error
}

func parseMAC(t *testing.T, value string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(value)
	require.NoError(t, err)

	return addr
}

func wifiCases(t *testing.T) []wifiCase {
	t.Helper()

	first := parseMAC(t, firstMAC)
	second := parseMAC(t, secondMAC)

	return []wifiCase{
		{
			name: "two interfaces",
			interfaces: []*wifi.Interface{
				{Name: firstName, HardwareAddr: first},
				{Name: secondName, HardwareAddr: second},
			},
			addresses: []net.HardwareAddr{first, second},
			names:     []string{firstName, secondName},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			addresses:  []net.HardwareAddr{},
			names:      []string{},
		},
		{
			name:      "nil interfaces",
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
		{
			name: "interface without address",
			interfaces: []*wifi.Interface{
				{Name: firstName},
			},
			addresses: []net.HardwareAddr{nil},
			names:     []string{firstName},
		},
		{
			name: "interfaces error",
			err:  errInterfaces,
		},
	}
}

func mockService(t *testing.T, tc wifiCase) servicewifi.WiFiService {
	t.Helper()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(tc.interfaces, tc.err).Once()

	return servicewifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := mockService(t, tc)
			addresses, err := service.GetAddresses()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces:")
				require.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.addresses, addresses)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := mockService(t, tc)
			names, err := service.GetNames()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces:")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.names, names)
		})
	}
}
