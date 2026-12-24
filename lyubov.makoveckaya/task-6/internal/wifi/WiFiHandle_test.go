package wifi_test

import (
	"errors"
	"testing"

	"github.com/Manicen/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

const (
	ifaceWlan0 = "wlan0"
	ifaceWlan1 = "wlan1"
)

var errWiFiHandle = errors.New("ExpectedError")

func TestWiFiHandle_GetNames(t *testing.T) {
	t.Parallel()

	testTable := []struct {
		name        string
		addrs       []string
		errExpected error
		wantNames   []string
	}{
		{
			name:        "multiple interfaces",
			addrs:       []string{macFirst, macSecond},
			errExpected: nil,
			wantNames:   []string{ifaceWlan0, ifaceWlan1},
		},
		{
			name:        "empty list",
			addrs:       nil,
			errExpected: nil,
			wantNames:   nil,
		},
		{
			name:        "interfaces error",
			addrs:       nil,
			errExpected: errWiFiHandle,
			wantNames:   nil,
		},
	}

	for _, tc := range testTable {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := &stubWiFi{
				ifaces: mockIfaces(tc.addrs),
				err:    tc.errExpected,
				calls:  0,
			}

			wifiService := wifi.New(client)
			names, err := wifiService.GetNames()

			require.Equal(t, 1, client.calls)

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.wantNames, names)
		})
	}
}
