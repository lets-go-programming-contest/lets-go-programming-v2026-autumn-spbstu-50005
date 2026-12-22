package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifipkg "github.com/Zahar-Z-V/task-6/internal/wifi"
)

type netFixture struct {
	label     string
	ifaces    []*wifi.Interface
	wantAddrs []net.HardwareAddr
	wantNames []string
	wantErr   error
}

func makeNetFixtures(t *testing.T) []netFixture {
	t.Helper()

	macA, err := net.ParseMAC("aa:bb:cc:00:00:01")
	require.NoError(t, err)
	macB, err := net.ParseMAC("aa:bb:cc:00:00:02")
	require.NoError(t, err)

	errDriver := errors.New("driver unavailable")

	return []netFixture{
		{
			label: "multiple_adapters",
			ifaces: []*wifi.Interface{
				{Name: "wlp2s0", HardwareAddr: macA},
				{Name: "wlp3s0", HardwareAddr: macB},
			},
			wantAddrs: []net.HardwareAddr{macA, macB},
			wantNames: []string{"wlp2s0", "wlp3s0"},
		},
		{
			label:     "empty_slice",
			ifaces:    []*wifi.Interface{},
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
		{
			label:     "nil_slice",
			ifaces:    nil,
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
		{
			label: "missing_mac",
			ifaces: []*wifi.Interface{
				{Name: "wlp2s0"},
			},
			wantAddrs: []net.HardwareAddr{nil},
			wantNames: []string{"wlp2s0"},
		},
		{
			label:   "driver_error",
			wantErr: errDriver,
		},
	}
}

func runWiFiCheck(
	t *testing.T,
	call func(wifipkg.WiFiService) (any, error),
	wantOK func(netFixture) any,
) {
	t.Helper()

	for _, fx := range makeNetFixtures(t) {
		t.Run(fx.label, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(fx.ifaces, fx.wantErr).Once()

			got, err := call(wifipkg.New(handle))

			if fx.wantErr != nil {
				require.ErrorIs(t, err, fx.wantErr)
				require.ErrorContains(t, err, "getting interfaces:")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, wantOK(fx), got)
		})
	}
}

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	runWiFiCheck(
		t,
		func(svc wifipkg.WiFiService) (any, error) { return svc.GetAddresses() },
		func(fx netFixture) any { return fx.wantAddrs },
	)
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	runWiFiCheck(
		t,
		func(svc wifipkg.WiFiService) (any, error) { return svc.GetNames() },
		func(fx netFixture) any { return fx.wantNames },
	)
}
