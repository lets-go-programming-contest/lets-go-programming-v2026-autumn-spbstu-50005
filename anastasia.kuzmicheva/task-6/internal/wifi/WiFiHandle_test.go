package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "task-6/internal/wifi"
)

var errDriver = errors.New("nl80211 error")

func TestWiFiService(t *testing.T) {
	t.Parallel()

	macA := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	macB := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	sample := []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: macA},
		{Name: "wlan1", HardwareAddr: macB},
	}

	cases := []struct {
		name      string
		checkAddr bool
		ifaces    []*wifi.Interface
		mockErr   error
		wantNames []string
		wantAddrs []net.HardwareAddr
		targetErr error
	}{
		{
			name:      "names ok",
			ifaces:    sample,
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:      "names empty",
			ifaces:    []*wifi.Interface{},
			wantNames: []string{},
		},
		{
			name:      "names error",
			mockErr:   errDriver,
			targetErr: errDriver,
		},
		{
			name:      "addresses ok",
			checkAddr: true,
			ifaces:    sample,
			wantAddrs: []net.HardwareAddr{macA, macB},
		},
		{
			name:      "addresses empty",
			checkAddr: true,
			ifaces:    []*wifi.Interface{},
			wantAddrs: []net.HardwareAddr{},
		},
		{
			name:      "addresses error",
			checkAddr: true,
			mockErr:   errDriver,
			targetErr: errDriver,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.ifaces, tc.mockErr).Once()

			svc := mywifi.New(handle)

			if tc.checkAddr {
				got, err := svc.GetAddresses()
				if tc.targetErr != nil {
					require.ErrorIs(t, err, tc.targetErr)
					require.ErrorContains(t, err, "list wifi interfaces")
					require.Nil(t, got)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tc.wantAddrs, got)

				return
			}

			got, err := svc.GetNames()
			if tc.targetErr != nil {
				require.ErrorIs(t, err, tc.targetErr)
				require.ErrorContains(t, err, "list wifi interfaces")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.wantNames, got)
		})
	}
}
