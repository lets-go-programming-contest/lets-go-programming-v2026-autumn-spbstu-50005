package wifi_test

import (
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	mywifi "github.com/xayse/task-6/internal/wifi"
)

type ifaceEntry struct {
	name string
	mac  string
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		wantErr error
		entries []ifaceEntry
		want    []net.HardwareAddr
	}{
		{
			name: "success",
			entries: []ifaceEntry{
				{name: "eth0", mac: "00:11:22:33:44:55"},
				{name: "eth1", mac: "aa:bb:cc:dd:ee:ff"},
			},
			want: []net.HardwareAddr{
				parseMAC(t, "00:11:22:33:44:55"),
				parseMAC(t, "aa:bb:cc:dd:ee:ff"),
			},
		},
		{
			name:    "empty interfaces",
			entries: nil,
			want:    []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			wantErr: net.ErrClosed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(mockIfaces(t, tc.entries), tc.wantErr)

			service := mywifi.New(mockWiFi)
			got, err := service.GetAddresses()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		wantErr error
		entries []ifaceEntry
		want    []string
	}{
		{
			name: "success",
			entries: []ifaceEntry{
				{name: "wlan0", mac: "11:22:33:44:55:66"},
				{name: "wlan1", mac: "66:55:44:33:22:11"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:    "empty interfaces",
			entries: nil,
			want:    []string{},
		},
		{
			name:    "interfaces error",
			wantErr: net.ErrClosed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(mockIfaces(t, tc.entries), tc.wantErr)

			service := mywifi.New(mockWiFi)
			got, err := service.GetNames()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func mockIfaces(t *testing.T, entries []ifaceEntry) []*mdwifi.Interface {
	t.Helper()

	interfaces := make([]*mdwifi.Interface, 0, len(entries))

	for idx, entry := range entries {
		iface := &mdwifi.Interface{
			Index:        idx + 1,
			Name:         entry.name,
			HardwareAddr: parseMAC(t, entry.mac),
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMAC(t *testing.T, addr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(addr)
	require.NoError(t, err)

	return hwAddr
}
