package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	"github.com/tarasovea/task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	hw1 := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	hw2 := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []net.HardwareAddr
		wantErr    bool
	}{
		{
			name: "success",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0", HardwareAddr: hw1},
				{Name: "wlan1", HardwareAddr: hw2},
			},
			want: []net.HardwareAddr{hw1, hw2},
		},
		{
			name:       "no interfaces",
			interfaces: []*mdwifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			err:     errExpected,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err)

			service := wifi.New(handle)

			got, err := service.GetAddresses()

			if tt.wantErr {
				require.ErrorIs(t, err, errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []string
		wantErr    bool
	}{
		{
			name: "success",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:       "no interfaces",
			interfaces: []*mdwifi.Interface{},
			want:       []string{},
		},
		{
			name:    "interfaces error",
			err:     errExpected,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err)

			service := wifi.New(handle)

			got, err := service.GetNames()

			if tt.wantErr {
				require.ErrorIs(t, err, errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
