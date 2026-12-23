package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errExpected = errors.New("expected error")

type testCase struct {
	name       string
	interfaces []*wifi.Interface
	err        error
	addrs      []net.HardwareAddr
	names      []string
}

func getTestCases() []testCase {
	firstAddr := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddr := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	return []testCase{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: firstAddr},
				{Name: "wlan1", HardwareAddr: secondAddr},
			},
			addrs: []net.HardwareAddr{firstAddr, secondAddr},
			names: []string{"wlan0", "wlan1"},
		},
		{
			name:       "no interfaces",
			interfaces: []*wifi.Interface{},
			addrs:      []net.HardwareAddr{},
			names:      []string{},
		},
		{
			name: "interfaces error",
			err:  errExpected,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, test := range getTestCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").Return(test.interfaces, test.err)

			addrs, err := myWifi.New(mockWifi).GetAddresses()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				assert.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.addrs, addrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, test := range getTestCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").Return(test.interfaces, test.err)

			names, err := myWifi.New(mockWifi).GetNames()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				assert.Nil(t, names)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.names, names)
		})
	}
}
